package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() error {

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(home, ".devfocus")

	err = os.MkdirAll(dir, os.ModePerm)
	if err != nil {
		return err
	}

	dbPath := filepath.Join(dir, "devfocus.db")

	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		activity TEXT,
		start_time DATETIME,
		end_time DATETIME,
		duration INTEGER
	);
	`

	_, err = DB.Exec(createTable)

	return err
}

func GetDB() *sql.DB {
	return DB
}
