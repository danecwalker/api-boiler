package database

import (
	"context"
	"database/sql"
	"time"

	"github.com/rs/zerolog"
	_ "modernc.org/sqlite"
)

// DB is the application's datastore dependency. It intentionally exposes the
// standard library *sql.DB so features do not couple to sqlite concrete types.
type DB struct {
	SQL *sql.DB
}

func Connect(ctx context.Context, url string, log zerolog.Logger) (*DB, error) {
	db, err := sql.Open("sqlite", url)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	log.Info().Msg("sqlite database connected")
	return &DB{SQL: db}, nil
}

func (db *DB) Close() {
	_ = db.SQL.Close()
}
