package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join(".", "blog.db")
	}
	var err error
	DB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Enable WAL mode and foreign keys
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA synchronous=NORMAL;",
	}
	for _, p := range pragmas {
		if _, err := DB.Exec(p); err != nil {
			log.Fatalf("Pragma error: %v", err)
		}
	}

	schema, err := os.ReadFile(filepath.Join("database", "schema.sql"))
	if err != nil {
		log.Fatalf("Failed to read schema: %v", err)
	}
	if _, err := DB.Exec(string(schema)); err != nil {
		log.Fatalf("Failed to run schema: %v", err)
	}
	log.Println("Database initialized.")
}
