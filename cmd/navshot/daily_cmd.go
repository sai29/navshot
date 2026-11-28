package main

import (
	"fmt"
	"navshot/internal/returns"
	"time"

	"github.com/spf13/cobra"
)

type dailyConfig struct {
	File string
	Date string
}

func newDailyCmd() *cobra.Command {
	cfg := &dailyConfig{}

	cmd := &cobra.Command{
		Use:   "daily",
		Short: "daily update NAV in DB and rolling returns in parquet",
		Long: `Read today's NAV from AMFI txt file for today and update DB with today's NAV
						and update parquet with rolling returns`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cfg.validate(); err != nil {
				return fmt.Errorf("daily: %w", err)
			}
			return runDaily(returns.DefaultRollingReturnsDir, cfg)
		},
	}

	f := cmd.Flags()
	f.StringVar(&cfg.Date, "date", time.Now().Format("2006-01-02"), "Nav date to keep")
	f.StringVar(&cfg.File, "file", "", "path to a saved AMFI NAV file")
	return cmd
}

func (c dailyConfig) validate() error {
	if c.File == "" {
		return fmt.Errorf("file is required")
	}

	return nil
}
