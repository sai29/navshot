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

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments")
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "list":
		runList()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
	}
}
