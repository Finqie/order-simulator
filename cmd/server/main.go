package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"math"
	"net/http"
	ob "order-simulator/internal/orderbook"
	"os"
	"strconv"
	"sync"
	"time"
)

func showBook(w http.ResponseWriter, r *http.Request, bb *ob.Book) {
	b, s := bb.Snapshot()
	answer := map[string][]ob.RestingOrder{"buys": b, "sales": s}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(answer)
}

type placeOrderRequest struct {
	Side       string `json:"side"`
	Owner      string `json:"owner"`
	Amount     int    `json:"amount"`
	LimitPrice int    `json:"limitPrice"`
}

var writeMtx sync.Mutex

func placeOrder(w http.ResponseWriter, r *http.Request, book *ob.Book, pool *pgxpool.Pool) {
	var req placeOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	var side ob.Side
	switch req.Side {
	case "buy":
		side = ob.Buy
	case "sell":
		side = ob.Sell
	default:
		http.Error(w, "bad side", http.StatusBadRequest)
		return
	}
	if req.Owner == "" || req.Amount <= 0 || req.LimitPrice <= 0 {
		http.Error(w, "owner, amount and limitPrice are required", http.StatusBadRequest)
		return
	}
	if req.Amount > math.MaxInt32 || req.LimitPrice > math.MaxInt32 {
		http.Error(w, "amount or limitPrice is too large", http.StatusBadRequest)
		return
	}
	writeMtx.Lock()
	defer writeMtx.Unlock()
	var id uint64
	if pool != nil {
		var err1 error
		id, err1 = saveOrder(r.Context(), pool, side, req.Owner, req.Amount, req.LimitPrice)
		if err1 != nil {
			log.Println("saveOrder:", err1)
			http.Error(w, "Can't connect to DB", http.StatusInternalServerError)
			return
		}
	}
	receipt, err2 := book.PlaceWithID(id, side, req.Owner, req.Amount, req.LimitPrice)
	if err2 != nil {
		log.Println("PlaceWithID", err2)
		http.Error(w, "Can't place the order", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(receipt)
}

func cancelOrder(w http.ResponseWriter, r *http.Request, book *ob.Book, pool *pgxpool.Pool) {
	// 1. взять текст номера из адреса
	textID := r.PathValue("id")
	id, err := strconv.ParseUint(textID, 10, 64)
	if err != nil {
		http.Error(w, "Can't convert id to int", http.StatusBadRequest)
		return
	}
	writeMtx.Lock()
	defer writeMtx.Unlock()
	if !book.IsOpen(id) {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}
	if pool != nil {
		if err := saveCancel(r.Context(), pool, id); err != nil {
			log.Println(err)
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
	}
	amountCANCELED, _ := book.Cancel(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"cancelled": amountCANCELED})
}

func restoreBook(ctx context.Context, pool *pgxpool.Pool, book *ob.Book) error {
	rows, err := pool.Query(ctx, `SELECT id, kind, COALESCE(side, 0), COALESCE(owner, ''), COALESCE(amount, 0), COALESCE(limit_price, 0), COALESCE(target_id, 0) FROM order_commands ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var kind, owner string
		var id, target_id uint64
		var side ob.Side
		var limit_price, amount int
		if err := rows.Scan(&id, &kind, &side, &owner, &amount, &limit_price, &target_id); err != nil {
			return err
		}
		if kind == "place" {
			_, err = book.PlaceWithID(id, side, owner, amount, limit_price)
			if err != nil {
				return err
			}
		} else if kind == "cancel" {
			var ok bool
			_, ok = book.Cancel(target_id)
			if !ok {
				return errors.New("cancel: order not found")
			}
		}
	}
	return rows.Err()
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=::1 port=5432 user=postgres dbname=order_simulator"
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	book := ob.Book{}
	err = restoreBook(ctx, pool, &book)
	if err != nil {
		log.Fatal("Can't restore", err)
	}
	log.Println("Book restored successfully")
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8081"
	}
	log.Fatal(http.ListenAndServe(addr, newRouter(&book, pool)))
}

func newRouter(book *ob.Book, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /book", func(w http.ResponseWriter, r *http.Request) {
		showBook(w, r, book)
	})
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		placeOrder(w, r, book, pool)
	})
	mux.HandleFunc("DELETE /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		cancelOrder(w, r, book, pool)
	})
	return mux
}
