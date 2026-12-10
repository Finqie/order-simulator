package main

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	ob "order-simulator/internal/orderbook"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestShowBook(t *testing.T) {
	bo := ob.Book{}
	if _, err := bo.Place(ob.Buy, "Anna", 4, 9900); err != nil {
		t.Fatal(err)
	}
	router := newRouter(&bo, nil)
	r := httptest.NewRequest("GET", "/book", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /book: получил статус %d , ожидали %d", w.Code, 200)
	}
	got := map[string][]ob.RestingOrder{}
	err := json.NewDecoder(w.Body).Decode(&got)
	if err != nil {
		t.Fatal(err)
	}
	buys := got["buys"]
	if len(buys) != 1 {
		t.Fatalf("Ожидали одну покупку, получили %d", len(buys))
	}
	order := buys[0]
	if order.Owner != "Anna" || order.Amount != 4 || order.Price != 9900 {
		t.Fatalf("Ожидали покупку Anna на 4 акции по 9900, получили %+v", order)
	}
	t.Log(got)
}

func TestPlaceOrder(t *testing.T) {
	book := ob.Book{}
	router := newRouter(&book, nil)
	body := strings.NewReader(`{"side":"buy","owner":"Анна","amount":4,"limitPrice":9900}`)
	r := httptest.NewRequest("POST", "/orders", body)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /orders: получил статус %d , ожидали %d. Ответ: %v", w.Code, 201, w.Body)
	}
	var receipt ob.Receipt
	if err := json.NewDecoder(w.Body).Decode(&receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Remaining != 4 {
		t.Fatalf("ожидали остаток 4, получили %d", receipt.Remaining)
	}
}

func TestPlaceOrderInvalidAmount(t *testing.T) {
	book := ob.Book{}
	router := newRouter(&book, nil)
	body := strings.NewReader(`{"side":"buy","owner":"Анна","amount":0,"limitPrice":9900}`)
	r := httptest.NewRequest("POST", "/orders", body)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST /orders: получил статус %d , ожидали %d. Ответ: %v", w.Code, http.StatusBadRequest, w.Body)
	}

}

func TestCancelOrder(t *testing.T) {
	book := ob.Book{}
	if _, err := book.Place(ob.Buy, "Anna", 4, 9900); err != nil {
		t.Fatal(err)
	}
	router := newRouter(&book, nil)
	r := httptest.NewRequest("DELETE", "/orders/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE /orders/1: получил статус %d, ожидали: %d", w.Code, http.StatusOK)
	}
	b, s := book.Snapshot()
	if len(b)+len(s) != 0 {
		t.Fatalf("В стакане остались заявки: покупки %+v, продажи: %+v", b, s)
	}
}

func TestRestoreBook(t *testing.T) {
	if os.Getenv("PGPASSWORD") == "" {
		t.Skip("PGPASSWORD is not set, skipping database test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, "host=::1 port=5432 user=postgres dbname=order_simulator_test")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal("Такой базы нету", err)
	}
	_, err = pool.Exec(ctx, "TRUNCATE order_commands RESTART IDENTITY")
	if err != nil {
		t.Fatal(err)
	}
	book := ob.Book{}
	router := newRouter(&book, pool)
	body := strings.NewReader(`{"side":"buy","owner":"Анна","amount":4,"limitPrice":9900}`)
	r := httptest.NewRequest("POST", "/orders", body)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /orders: получил статус %d , ожидали %d. Ответ: %v", w.Code, 201, w.Body)
	}
	body = strings.NewReader(`{"side":"sell","owner":"Егор","amount":2,"limitPrice":9900}`)
	r = httptest.NewRequest("POST", "/orders", body)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /orders: получил статус %d , ожидали %d. Ответ: %v", w.Code, 201, w.Body)
	}
	body = strings.NewReader(`{"side":"buy","owner":"Жечка","amount":2,"limitPrice":9000}`)
	r = httptest.NewRequest("POST", "/orders", body)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /orders: получил статус %d , ожидали %d. Ответ: %v", w.Code, 201, w.Body)
	}
	r = httptest.NewRequest("DELETE", "/orders/1", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE /orders/1: получил статус %d, ожидали: %d", w.Code, http.StatusOK)
	}
	book1 := ob.Book{}
	err = restoreBook(ctx, pool, &book1)
	if err != nil {
		t.Fatal("RestoreBook error", err)
	}
	b1, s1 := book1.Snapshot()
	b, s := book.Snapshot()
	if !slices.Equal(b1, b) || !slices.Equal(s1, s) {
		t.Fatalf("Books are not equal. book: %+v %+v book1: %+v %+v", b, s, b1, s1)
	}
}
