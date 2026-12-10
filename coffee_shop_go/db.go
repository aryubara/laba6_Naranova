package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func connectToDb(connStr string) (*sql.DB, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть подключение к PostgreSQL: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("не удалось открыть подключение к PostgreSQL: %w", err)
	}

	return db, nil
}
