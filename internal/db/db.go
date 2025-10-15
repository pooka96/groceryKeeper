package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func Connect() *sql.DB {
	db, err := sql.Open("sqlite", "inventory.db")
	if err != nil {
		log.Fatal(err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS groceries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		quantity REAL DEFAULT 1,
		unit TEXT NOT NULL
	);
	`
	if _, err := db.Exec(createTable); err != nil {
		log.Fatal("Error creating table:", err)
	}

	return db
}
