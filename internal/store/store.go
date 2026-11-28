package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Stats struct {
	SchemeCount int
	NavCount    int64
	MinDate     string
	MaxDate     string
}

func OpenWrite(path string) (*sql.DB, error) {
	return open(path, "rw")
}

func Open(path string) (*sql.DB, error) {
	return open(path, "ro")
}

func open(path, mode string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?mode=%s", path, mode)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func LoadStats(db *sql.DB) (Stats, error) {
	var s Stats

	err := db.QueryRow(`SELECT COUNT(*) FROM schemes`).Scan(&s.SchemeCount)
	if err != nil {
		return s, err
	}

	err = db.QueryRow(`SELECT COUNT(*), min(date), MAX(date) FROM nav`).Scan(
		&s.NavCount, &s.MinDate, &s.MaxDate,
	)

	if err != nil {
		return s, err
	}

	return s, nil
}
