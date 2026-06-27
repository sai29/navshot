package main

import (
	"fmt"
	"navshot/internal/jsonlog"
	"os"
)

func runServe() error {
	app := &application{
		config: config{
			port: 8080,
			env:  "development",
		},
		logger: jsonlog.NewLogger(os.Stdout, jsonlog.LevelInfo),
	}

	fmt.Println("server: starting on http://localhost:8080")
	if err := app.serve(); err != nil {
		app.logger.PrintFatal(err, nil)
	}
	return nil
}
