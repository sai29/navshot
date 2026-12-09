package main

import (
	"database/sql"
	"navshot/internal/jsonlog"
	"sync"

	"github.com/spf13/cobra"
)

type config struct {
	port int
	env  string
}

type application struct {
	config config
	db     *sql.DB
	logger *jsonlog.Logger
	wg     sync.WaitGroup
}

const defaultDBPath = "funds.db"

var dbPath string

var rootCmd = &cobra.Command{
	Use:           "navshot",
	Short:         "Indian mutual fund rolling returns",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbPath, "db", defaultDBPath, "path to SQLite database")

	rootCmd.AddCommand(newDailyCmd())
	rootCmd.AddCommand(newBackfillCmd())
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newServeCommand())
}
