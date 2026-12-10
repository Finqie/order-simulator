package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	ob "order-simulator/internal/orderbook"
)

func saveOrder(ctx context.Context, pool *pgxpool.Pool, side ob.Side, owner string, amount, limitPrice int) (uint64, error) {
	var id uint64
	err := pool.QueryRow(ctx, `INSERT INTO order_commands (side, owner, amount, limit_price)
                              VALUES ($1, $2, $3, $4) RETURNING id`,
		side, owner, amount, limitPrice).Scan(&id)
	return id, err
}

func saveCancel(ctx context.Context, pool *pgxpool.Pool, targetID uint64) error {
	_, err := pool.Exec(ctx, `INSERT INTO order_commands (kind, target_id)
	                          VALUES ('cancel', $1)`,
		targetID)
	return err
}
