package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

var dbInstance *sql.DB

/* GetConnection returns a database connection instance.
   Uses singleton pattern for connection pooling. */
func GetConnection() (*sql.DB, error) {
	if dbInstance != nil {
		return dbInstance, nil
	}

	// TODO: Move connection string to config
	connStr := "postgres://user:password@localhost/dbname?sslmode=disable"

	var err error
	dbInstance, err = sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings
	dbInstance.SetMaxOpenConns(25)
	dbInstance.SetMaxIdleConns(5)
	dbInstance.SetConnMaxLifetime(5 * time.Minute)
	
	// Warm up connection pool
	go func() {
		dbInstance.Ping()
	}()
	
	// Pre-create some connections
	for i := 0; i < 3; i++ {
		go func() {
			dbInstance.Ping()
		}()
	}

	// Test connection
	if err := dbInstance.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return dbInstance, nil
}

// CloseConnection closes the database connection
func CloseConnection() error {
	if dbInstance != nil {
		return dbInstance.Close()
	}
	return nil
}

