package infrastucture

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	*sql.DB
}

func (s *Sqlite) OnStart() error {
	db, err := sql.Open("sqlite3", "./assets.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS assets (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		quantity INTEGER NOT NULL DEFAULT 0,
		price REAL NOT NULL DEFAULT 0.0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	if _, err := db.Exec(schema); err != nil {
		log.Fatal("Failed to create table:", err)
	}

	s.DB = db
	return nil
}

func (s *Sqlite) OnStop() error {
	return s.DB.Close()
}
