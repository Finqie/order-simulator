package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

    conn, err := pgx.Connect(ctx, "host=::1 port=5432 user=postgres dbname=order_simulator")
    if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(context.Background())

	if err := conn.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	var owner string
    var amount, limitPrice int

    err = conn.QueryRow(ctx, `
        SELECT owner, amount, limit_price
        FROM order_commands
        WHERE id = $1 `, 1).Scan(&owner, &amount, &limitPrice)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(owner, amount, limitPrice)
}
