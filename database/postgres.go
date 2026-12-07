
package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(databaseURL string) (*sql.DB, error) {

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Printf(
			"[DATABASE ERROR] Failed to open database connection | Error: %v",
			err,
		)

		return nil, fmt.Errorf("open database: %w", err)
	}

	// Connection Pool
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	// Test database connection
	if err := db.Ping(); err != nil {

		log.Printf(
			"[DATABASE ERROR] Database ping failed | Error: %v",
			err,
		)

		if closeErr := db.Close(); closeErr != nil {
			log.Printf(
				"[DATABASE ERROR] Failed to close database connection | Error: %v",
				closeErr,
			)
		}

		return nil, fmt.Errorf("ping database: %w", err)
	}

	log.Println("[DATABASE] Successfully connected to PostgreSQL")

	return db, nil
}
