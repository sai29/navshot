package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"navshot/internal/store"
	"os"
	"strconv"
	"strings"
	"time"
)

type navUpdate struct {
	SchemeCode int
	Nav        float64
	Date       string
}

func runDaily(outDir string, cfg *dailyConfig) error {
	db, err := store.OpenWrite(dbPath)
	if err != nil {
		return fmt.Errorf("runDaily: open db: %w\n", err)
	}
	defer db.Close()

	rows, err := parseNavFile(cfg)
	if err != nil {
		return err
	}

	inserted, err := insertNavs(db, rows)
	if err != nil {
		return err
	}

	for _, schemeCode := range inserted {
		if err := backfillScheme(db, schemeCode, outDir); err != nil {
			return err
		}
	}

	fmt.Printf("inserted len is %d\n", len(inserted))

	fmt.Printf("daily: parsed %d rows\n", len(rows))

	if len(rows) > 0 {
		fmt.Printf("daily: first scheme=%d nav=%v data=%s\n",
			rows[0].SchemeCode, rows[0].Nav, rows[0].Date)
	}
	return nil
}

func insertNavs(db *sql.DB, rows []navUpdate) ([]int, error) {
	inserted := []int{}
	tx, err := db.Begin()
	if err != nil {
		return []int{}, err
	}
	defer tx.Rollback()

	find, err := tx.Prepare(`SELECT 1 FROM nav WHERE scheme_code = ? AND date = ?`)
	if err != nil {
		return []int{}, err
	}
	defer find.Close()

	insert, err := tx.Prepare(`INSERT INTO nav (scheme_code, date, nav) VALUES (?, ?, ?)`)
	if err != nil {
		return []int{}, err
	}
	defer insert.Close()

	for _, row := range rows {
		var id int
		err := find.QueryRow(row.SchemeCode, row.Date).Scan(&id)
		if err == sql.ErrNoRows {
			if _, err := insert.Exec(row.SchemeCode, row.Date, row.Nav); err != nil {
				return []int{}, err
			} else {
				inserted = append(inserted, row.SchemeCode)
			}
			continue
		}
		if err != nil {
			return []int{}, err
		}
	}
	return inserted, tx.Commit()
}

func parseNavFile(cfg *dailyConfig) ([]navUpdate, error) {
	f, err := os.Open(cfg.File)
	if err != nil {
		return nil, fmt.Errorf("open nav file: %w", err)
	}
	defer f.Close()

	var out []navUpdate
	sc := bufio.NewScanner(f)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		fields := strings.Split(line, ";")
		if len(fields) < 8 {
			continue
		}

		code, err := strconv.Atoi(strings.TrimSpace(fields[0]))
		if err != nil {
			continue
		}

		nav, err := strconv.ParseFloat(strings.TrimSpace(fields[6]), 64)
		if err != nil {
			continue
		}

		parsed, err := time.Parse("02-Jan-2006", strings.TrimSpace(fields[7]))
		if err != nil {
			continue
		}

		if parsed.Format("2006-01-02") != cfg.Date {
			continue
		}

		out = append(out, navUpdate{
			SchemeCode: code,
			Nav:        nav,
			Date:       parsed.Format("2006-01-02"),
		})
	}

	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("scan nav file: %w", err)
	}
	return out, nil
}
