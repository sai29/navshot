package main

import (
	"fmt"
	"navshot/internal/store"
	"os"
)

func runList() {
	db, err := store.Open(defaultDBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "list: open db: %v\n", err)
		os.Exit(1)
	}

	defer db.Close()

	stats, err := store.LoadStats(db)
	if err != nil {
		fmt.Fprintf(os.Stderr, "list: query: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("db: %s\n", defaultDBPath)
	fmt.Printf("schemes: %d\n", stats.SchemeCount)
	fmt.Printf("nav rows: %d\n", stats.NavCount)
	fmt.Printf("nav dates %s .. %s\n", stats.MinDate, stats.MaxDate)
}
