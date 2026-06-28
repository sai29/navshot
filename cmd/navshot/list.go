package main

import (
	"fmt"
	"navshot/internal/store"
)

func runList(dbPath string) error {
	db, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("list: open db: %w\n", err)
	}

	defer db.Close()

	stats, err := store.LoadStats(db)
	if err != nil {
		return fmt.Errorf("list: query: %w\n", err)
	}

	fmt.Printf("db: %s\n", dbPath)
	fmt.Printf("schemes: %d\n", stats.SchemeCount)
	fmt.Printf("nav rows: %d\n", stats.NavCount)
	fmt.Printf("nav dates %s .. %s\n", stats.MinDate, stats.MaxDate)
	return nil
}
