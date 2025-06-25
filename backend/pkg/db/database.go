package db

import (
	"database/sql"
	"fmt"
	"log"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3" // Import SQLite driver
)

// Global DB instance
var DB *sql.DB

func InitDB() {
	dbPath := filepath.Join("backend", "pkg", "db", "sqlite", "socialdb.db")
	log.Printf("Database path: %s", dbPath)

	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal("Error opening database:", err)
	}

	// Test database connection
	if err = DB.Ping(); err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	// Verify table creation
	var tableName string
	err = DB.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='users_test'").Scan(&tableName)
	if err != nil {
		log.Fatal("Table was not created:", err)
	}

	log.Println("Database and table initialized successfully")
}

// GetUserNicknameByID retrieves a user's nickname by their ID
func GetUserNicknameByID(userID int) (string, error) {
	var nickname string
	err := DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&nickname)
	if err != nil {
		return "", fmt.Errorf("error getting user nickname: %v", err)
	}
	return nickname, nil
}
