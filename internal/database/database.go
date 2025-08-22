package database

import (
	"context"
	"fmt"
	"log"

	"subscription-service/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDBPool(cfg *config.Config) (*pgxpool.Pool, error) {
	connString := cfg.GetDBConnectionString()

	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("unable to parse connection string: %v", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %v", err)
	}

	// Проверяем соединение
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %v", err)
	}

	log.Println("Successfully connected to database")
	return pool, nil
}
