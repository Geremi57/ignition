package db

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"fmt"
)

var DB *sql.DB

func Setup() {
	var err error
	DB, err = sql.Open("sqlite3", "./ignition.db")
	schema := `
	CREATE TABLE IF NOT EXISTS users(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
		`
	_, err = DB.Exec(schema)
	if err != nil {
		fmt.Println("failed to create table")
		return
	}
}
