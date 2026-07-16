package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"go-gin-postgres/internal/config"
)

func InitDB() (*sql.DB, error) {
	dsn := config.AppConfig.DB.DSN()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(config.AppConfig.DB.MaxOpenConns)
	db.SetMaxIdleConns(config.AppConfig.DB.MaxIdleConns)

	return db, nil
}