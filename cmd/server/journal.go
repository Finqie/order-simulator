package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	ob "order-simulator"
)

func saveOrder(ctx context.Context, pool *pgxpool.Pool, id uint64, side ob.Side, owner string, amount, limitPrice int) error {
	_, err := pool.Exec(ctx, `INSERT INTO order_commands (id, side, owner, amount, limit_price)
                              VALUES ($1, $2, $3, $4, $5)`,
		id, side, owner, amount, limitPrice)
	return err
}

func saveCancel(ctx context.Context, pool *pgxpool.Pool, cmdID, targetID uint64) error {
	_, err := pool.Exec(ctx, `INSERT INTO order_commands (id, kind, target_id)
	                          VALUES ($1, 'cancel', $2)`,
		cmdID, targetID)
	return err
}
