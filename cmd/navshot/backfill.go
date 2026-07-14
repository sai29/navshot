package main

import (
	"context"
	"database/sql"
	"fmt"
	"navshot/internal/returns"
	"navshot/internal/store"
	"os"
	"sync"
	"sync/atomic"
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

func runBackfill(outDir string, cfg backfillConfig) error {

	db, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("runbackFill: open db: %w\n", err)
	}
	defer db.Close()

	codes, err := store.ListSchemes(context.Background(), db)
	if err != nil {
		return fmt.Errorf("runbackFill: Error store.ListSchemes -> %w\n", err)
	}

	if cfg.Limit > 0 && cfg.Limit < len(codes) {
		codes = codes[:cfg.Limit]
	}

	schemeCount := len(codes)

	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("mkdir output: %w\n", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobs := make(chan int, len(codes))
	fmt.Printf("backfill: start db=%s workers=%d schemes=%d resume=%v strict=%v out=%s\n",
		dbPath, cfg.Workers, schemeCount, cfg.Resume, cfg.Strict, outDir)

	var wg sync.WaitGroup
	var mu sync.Mutex
	var ok, skip, fail int
	var failOnce sync.Once
	var firstErr error
	var processed atomic.Int32

	start := time.Now()

	for w := 0; w < cfg.Workers; w++ {

		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for code := range jobs {

				if err := ctx.Err(); err != nil {
					return
				}
				path := returns.RollingReturnsPath(outDir, code)

				if cfg.Resume && parquetExists(path) {
					mu.Lock()
					skip++
					mu.Unlock()
					n := processed.Add(1)

					fmt.Printf("backfill: [%d/%d] worker=%d scheme=%d skip\n", n, schemeCount, workerID, code)
					continue
				}

				jobStart := time.Now()
				if err := backfillScheme(db, code, outDir); err != nil {
					mu.Lock()
					fail++
					mu.Unlock()
					n := processed.Add(1)
					fmt.Fprintf(os.Stderr,
						"backfill: [%d/%d] worker=%d scheme=%d fail (%s): %v\n",
						n, schemeCount, workerID, code, time.Since(jobStart).Round(time.Millisecond), err)

					if cfg.Strict {
						failOnce.Do(func() {
							firstErr = fmt.Errorf("strict mode: scheme %d failed: %w", code, err)
							fmt.Fprintf(os.Stderr, "backfill: strict fail on scheme=%d, cancelling workers\n", code)
							cancel()
						})
					}
					continue
				}

				mu.Lock()
				ok++
				mu.Unlock()
				n := processed.Add(1)
				fmt.Printf("backfill: [%d/%d] worker=%d scheme=%d ok (%s)\n",
					n, schemeCount, workerID, code, time.Since(jobStart).Round(time.Millisecond))
			}
		}(w)
	}

	for _, c := range codes {
		jobs <- c.Code
	}
	close(jobs)

	wg.Wait()

	elapsed := time.Since(start)
	done := ok + skip + fail
	rate := float64(done) / elapsed.Seconds()
	fmt.Printf("backfill: done ok=%d skip=%d fail=%d total=%d elapsed=%s (%.1f schemes/s)\n",
		ok, skip, fail, done, elapsed.Round(time.Millisecond), rate)

	if firstErr != nil {
		return firstErr
	}
	return nil

}

func parquetExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}
