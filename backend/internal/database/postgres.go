package database

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, errors.New("invalid database connection configuration")
	}

	poolConfig.MaxConns = 5
	poolConfig.MinConns = 0
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.ConnConfig.ConnectTimeout = 10 * time.Second

	connectionCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(connectionCtx, poolConfig)
	if err != nil {
		return nil, errors.New("could not create database connection pool")
	}

	if err := pool.Ping(connectionCtx); err != nil {
		pool.Close()
		return nil, errors.New(
			"could not reach database; check DATABASE_URL, credentials and network",
		)
	}

	return pool, nil
}
