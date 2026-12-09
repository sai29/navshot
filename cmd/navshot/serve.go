package main

import (
	"fmt"
	"navshot/internal/jsonlog"
	"navshot/internal/store"
	"os"
)

func runServe() error {
	db, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("serve: opendb: %w", err)
	}
	defer db.Close()

	app := &application{
		config: config{
			port: 8080,
			env:  "development",
		},
		db:     db,
		logger: jsonlog.NewLogger(os.Stdout, jsonlog.LevelInfo),
	}

	fmt.Println("server: starting on http://localhost:8080")
	if err := app.serve(); err != nil {
		app.logger.PrintFatal(err, nil)
	}

	return nil
}
