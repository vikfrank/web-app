package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// InitDB initializes the connection pool
func InitDB(dataSourceName string) (*sql.DB, error) {
	// Open a connection pool
	db, err := sql.Open("pgx", dataSourceName)
	if err != nil {
		return nil, err
	}

	// Configure the connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify the connection works
	if err = db.Ping(); err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected to the PostgreSQL database!")
	return db, nil
}
