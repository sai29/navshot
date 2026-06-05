package main

import (
	"fmt"
	"navshot/internal/jsonlog"
	"os"
	"sync"
)

type config struct {
	port int
	env  string
}

type application struct {
	config config
	logger *jsonlog.Logger
	wg     sync.WaitGroup
}

const defaultDBPath = "funds.db"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "serve":
		runServe()
	case "fetch":
		runFetch()
	case "list":
		runList()
	case "backfill":
		runBackFill()
	case "daily":
		runDaily()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
	}
}
