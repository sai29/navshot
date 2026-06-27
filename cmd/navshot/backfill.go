package main

import (
	"context"
	"database/sql"
	"fmt"
	"navshot/internal/returns"
	"navshot/internal/store"
	"os"
	"time"
)

const testSchemeCode = 119063

func backfillScheme(db *sql.DB, schemeCode int, outDir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	points, err := store.LoadNavSeries(ctx, db, schemeCode)
	if err != nil {
		return err
	}

	if len(points) == 0 {
		return fmt.Errorf("No NAV rows for the scheme %d", schemeCode)
	}
	rows := returns.ComputeReturns(points)

	path := returns.RollingReturnsPath(outDir, schemeCode)

	if err := returns.WriteRollingReturns(path, rows); err != nil {
		return fmt.Errorf("write parquet: %w", err)
	}
	return nil

}

func runBackfill(dbPath string, outDir string, cfg backfillConfig) error {

	db, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("runbackFill: open db: %v\n", err)
	}
	defer db.Close()

	codes, err := store.ListSchemes(context.Background(), db)
	if err != nil {
		return fmt.Errorf("runbackFill: Error store.ListSchemes -> %v\n", err)
	}

	if cfg.Limit > 0 && cfg.Limit < len(codes) {
		codes = codes[:cfg.Limit]
	}

	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("runbackFill: Error MkdirAll data/parquet/rolling_returns creation> %v\n", err)
	}

	var ok, skip, fail int
	start := time.Now()

	for i, code := range codes {
		path := returns.RollingReturnsPath(outDir, code.Code)

		if cfg.Resume && parquetExists(path) {
			skip++
			fmt.Printf("backfill: %d/%d scheme=%d skip\n", i+1, len(codes), code.Code)
			continue
		}

		if err := backfillScheme(db, code.Code, outDir); err != nil {
			fail++
			fmt.Fprintf(os.Stderr, "backfill: scheme %d: %v\n", code.Code, err)
			if cfg.Strict {
				return fmt.Errorf("strict mode: scheme %d failed", code.Code)
			}
			continue
		}

		ok++
		fmt.Printf("backfill: %d/%d scheme=%d ok\n", i+1, len(codes), code.Code)
	}

	elapsed := time.Since(start)
	fmt.Printf("backfill: done ok=%d skip=%d fail=%d elapsed=%s\n", ok, skip, fail, elapsed)
	return nil
}

func parquetExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}
