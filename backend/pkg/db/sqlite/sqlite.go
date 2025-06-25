package sqlite

import (
	"database/sql"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

// Connect establishes a connection to the SQLite database.
func Connect() *sql.DB {
	db, err := sql.Open("sqlite3", "backend/pkg/db/sqlite/socialdb.db?_journal_mode=WAL&busy_timeout=10000") // Simplified path
	if err != nil {
		log.Fatal(err)
	}
	return db
}

// Migrate runs the database migrations.
func Migrate() {
	// Connect to the database
	db := Connect()
	defer db.Close()

	// Create a new migration instance
	m, err := migrate.New(
		"file://backend/pkg/db/migrations/sqlite",
		"sqlite3://backend/pkg/db/sqlite/socialdb.db", // Fixed protocol
	)
	if err != nil {
		log.Printf("Migration error: %v", err)
		return
	}

	// Apply migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Printf("Migration failed: %v", err)
		return
	}

	log.Println("Migrations applied successfully!")
}
