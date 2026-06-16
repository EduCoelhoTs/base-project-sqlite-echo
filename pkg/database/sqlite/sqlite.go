package sqlite

import (
	"database/sql"
	"log/slog"

	_ "modernc.org/sqlite"
)

type SQLite struct {
	Name string
	db   *sql.DB
}

func New(name string) *SQLite {
	return &SQLite{Name: name}
}

func (s *SQLite) DSN() string {
	return s.Name
}

func (s *SQLite) Connect() (*sql.DB, error) {
	db, err := sql.Open("sqlite", s.DSN())
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	slog.Info("Successfully connected to SQLite database", "name", s.Name)

	s.db = db

	return db, nil
}

func (s *SQLite) Close() {
	if s.db != nil {
		s.db.Close()
	}
}
