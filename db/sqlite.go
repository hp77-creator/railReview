package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitSQLite(filepath string) {
	var err error
	DB, err = sql.Open("sqlite3", filepath)
	if err != nil {
		log.Fatalf("Failed to open SQLite database: %v", err)
	}

	// Crucial for high concurrency writes in SQLite
	_, err = DB.Exec("PRAGMA journal_mode=WAL;")
	if err != nil {
		log.Fatalf("Failed to enable WAL mode: %v", err)
	}

	// Optimize write performance with WAL
	_, err = DB.Exec("PRAGMA synchronous=NORMAL;")
	if err != nil {
		log.Printf("Warning: failed to set PRAGMA synchronous: %v", err)
	}

	// Enforce foreign keys (SQLite disables them by default)
	_, err = DB.Exec("PRAGMA foreign_keys=ON;")
	if err != nil {
		log.Fatalf("Failed to enable foreign keys: %v", err)
	}

	// Set max open connections to 1 for reliable writes without "database is locked"
	DB.SetMaxOpenConns(1)

	// Load schema
	schema, err := os.ReadFile("db/schema.sql")
	if err != nil {
		log.Fatalf("Failed to read schema.sql: %v", err)
	}

	// Execute schema to create tables if they don't exist
	_, err = DB.Exec(string(schema))
	if err != nil {
		log.Fatalf("Failed to write schema to DB: %v", err)
	}

	log.Println("✅ SQLite Initialized successfully with WAL mode.")
}
