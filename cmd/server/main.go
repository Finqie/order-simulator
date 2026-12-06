package main

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	ob "order-simulator"
	"strconv"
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
	receipt, err := book.Place(side, req.Owner, req.Amount, req.LimitPrice)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if pool != nil {
		err1 := saveOrder(r.Context(), pool, receipt.ID, side, req.Owner, req.Amount, req.LimitPrice)
		if err1 != nil {
			log.Println("saveOrder:", err1)
			http.Error(w, "Can't connect to DB", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(receipt)
}

//func saveOrder(ctx context.Context, pool *pgxpool.Pool, id uint64, side ob.Side, owner string, amount, limitPrice int) error {
//	_, err := pool.Exec(ctx, `INSERT INTO order_commands (id, side, owner, amount, limit_price)
//                              VALUES ($1, $2, $3, $4, $5)`,
//		id, side, owner, amount, limitPrice)
//	return err
//}

func cancelOrder(w http.ResponseWriter, r *http.Request, book *ob.Book, pool *pgxpool.Pool) {
	// 1. взять текст номера из адреса
	textID := r.PathValue("id")
	id, err := strconv.ParseUint(textID, 10, 64)
	if err != nil {
		http.Error(w, "Can't convert id to int", http.StatusBadRequest)
		return
	}
	amountCANCELED, ok := book.Cancel(id)
	if !ok {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"cancelled": amountCANCELED})
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, "host=::1 port=5432 user=postgres dbname=order_simulator")
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	book := ob.Book{}
	_, err = book.Place(ob.Buy, "Anna", 4, 9900)
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(http.ListenAndServe("127.0.0.1:8081", newRouter(&book, pool)))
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
