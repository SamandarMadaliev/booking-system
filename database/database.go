package database

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")

	if err != nil {
		panic("Failed to connect to the database")
	}

	DB.SetMaxOpenConns(3)
	DB.SetMaxIdleConns(2)
	createTables()
}

func createTables() {
	createEventTable := `
		CREATE TABLE IF NOT EXISTS events (
		    id INTEGER PRIMARY KEY AUTOINCREMENT,
		    name TEXT NOT NULL,
		    description TEXT NOT NULL,
		    location TEXT NOT NULL,
		    date_time DATETIME NOT NULL,
		    user_id INTEGER
		)
	`
	_, err := DB.Exec(createEventTable)
	if err != nil {
		panic("Failed to create tables")
	}
}
