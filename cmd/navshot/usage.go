package main

import (
	"fmt"
	"os"
)

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: navshot <command>")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, " list      list schemes (not implemented)")
	fmt.Fprintln(os.Stderr, " fetch     fetch one fund's history (not implemented)")
	fmt.Fprintln(os.Stderr, " backfill  backfill all funds history(not implemented)")
	fmt.Fprintln(os.Stderr, " daily 	run daily AMFI ETL(not implemented)")
	fmt.Fprintln(os.Stderr, " serve 	HTTP server")

	fmt.Fprintln(os.Stderr, " default SQLite path: funds.db (project root)")
}
