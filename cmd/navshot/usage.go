package main

import (
	"fmt"
	"os"
)

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: navshot <command>")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, " list      fetch master fund list from mfapi.in")
	fmt.Fprintln(os.Stderr, " fetch     fetch one fund's history (debug)")
	fmt.Fprintln(os.Stderr, " backfill  backfill all funds history")
	fmt.Fprintln(os.Stderr, " daily 	run daily AMFI ETL")
	fmt.Fprintln(os.Stderr, " serve 	start static file server")
}
