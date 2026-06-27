package main

import (
	"fmt"
	"navshot/internal/returns"

	"github.com/spf13/cobra"
)

type backfillConfig struct {
	Limit   int
	Resume  bool
	Strict  bool
	Workers int
}

func newBackfillCmd() *cobra.Command {
	cfg := &backfillConfig{}

	cmd := &cobra.Command{
		Use:   "backfill",
		Short: "Export rolling returns to Parquet",
		Long: `Read NAV history from SQLite and write one Parquet file per scheme under
						data/parquet/rolling_returns.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cfg.validate(); err != nil {
				return fmt.Errorf("backfill: %w", err)
			}
			return runBackfill(dbPath, returns.DefaultRollingReturnsDir, *cfg)
		},
	}

	f := cmd.Flags()
	f.IntVar(&cfg.Limit, "limit", 0, "max schemes to process (0 = all)")
	f.BoolVar(&cfg.Resume, "resume", false, "skip schemes with existing parquet output")
	f.BoolVar(&cfg.Strict, "strict", false, "exit on first scheme error")
	f.IntVar(&cfg.Workers, "workers", 1, "parallel workers")

	return cmd

}

func (c backfillConfig) validate() error {
	if c.Limit < 0 {
		return fmt.Errorf("limit must be >= 0")
	}
	if c.Workers < 1 {
		return fmt.Errorf("workers must be >= 1")
	}
	return nil
}
