package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var (
	DB   *sql.DB
	once sync.Once
)

// InitDB initializes the SQLite database
func InitDB() error {

	var initErr error

	once.Do(func() {

		home, err := os.UserHomeDir()
		if err != nil {
			initErr = err
			return
		}

		dir := filepath.Join(home, ".devfocus")

		err = os.MkdirAll(dir, os.ModePerm)
		if err != nil {
			initErr = err
			return
		}

		dbPath := filepath.Join(dir, "devfocus.db")

		DB, err = sql.Open("sqlite3", dbPath)
		if err != nil {
			initErr = err
			return
		}

		// SQLite performance optimizations
		DB.Exec("PRAGMA journal_mode=WAL;")
		DB.Exec("PRAGMA synchronous=NORMAL;")
		DB.Exec("PRAGMA foreign_keys=ON;")

		// Connection pool tuning
		DB.SetMaxOpenConns(1)
		DB.SetMaxIdleConns(1)
		DB.SetConnMaxLifetime(time.Hour)

		err = createTables()
		if err != nil {
			initErr = err
			return
		}
	})

	return initErr
}

func createTables() error {

	tx, err := DB.Begin()
	if err != nil {
		return err
	}

	createSessions := `
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		activity TEXT NOT NULL,
		start_time DATETIME,
		end_time DATETIME,
		duration INTEGER
	);
	`

	createActivities := `
	CREATE TABLE IF NOT EXISTS activities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL
	);
	`

	createGoals := `
	CREATE TABLE IF NOT EXISTS goals (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		activity TEXT UNIQUE,
		target_minutes INTEGER
	);
	`

	queries := []string{
		createSessions,
		createActivities,
		createGoals,
	}

	for _, q := range queries {

		_, err := tx.Exec(q)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

// GetDB returns the database connection
func GetDB() *sql.DB {
	return DB
}
