package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	ob "order-simulator"
	"strings"
	"testing"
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
