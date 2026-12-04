package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	ob "order-simulator"
)

func hello(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	fmt.Fprintf(w, "Hello, %s!", name)
}

func showBook(w http.ResponseWriter, r *http.Request, bb *ob.Book) {
	b, s := bb.Snapshot()
	answer := map[string][]ob.RestingOrder{"buys": b, "sales": s}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(answer)
}

type placeOrderRequest struct{
    Side string `json:"side"`
    Owner string `json:"owner"`
    Amount     int    `json:"amount"`
	LimitPrice int    `json:"limitPrice"`
}

func placeOrder(w http.ResponseWriter, r *http.Request, book *ob.Book) {
	var req placeOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	var side ob.Side
	switch req.Side{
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
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(receipt)
}

func main() {
	book := ob.Book{}
	_, err := book.Place(ob.Buy, "Anna", 4, 9900)
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", newRouter(&book)))
}

func newRouter(book *ob.Book) http.Handler{
    mux := http.NewServeMux()
    mux.HandleFunc("GET /book", func(w http.ResponseWriter, r *http.Request){
        showBook(w, r, book)
    })
    mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request){
        placeOrder(w,r,book)
    })
    return mux
}
