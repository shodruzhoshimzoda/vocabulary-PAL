package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connection to PostgreSQL
func NewPostgresPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {


	// create pool to database
	pool, err := pgxpool.New(ctx, databaseURL) 
	if err != nil {
		return nil, fmt.Errorf("create pool %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5 * time.Second)

	defer cancel()

	// Ping to database
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database %w", err)
	}

	return pool, nil	// return  our connection

}