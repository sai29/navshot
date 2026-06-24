package main

import (
	"context"
	"fmt"
	"navshot/internal/returns"
	"navshot/internal/store"
	"os"
	"time"
)

const testSchemeCode = 119063

func runbackFill() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := store.Open(defaultDBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "runbackFill: open db: %v\n", err)
		os.Exit(1)
	}

	defer db.Close()
	points, err := store.LoadNavSeries(ctx, db, testSchemeCode)
	if err != nil {
		fmt.Fprintf(os.Stderr, "backFill: LoadNavSeries err -> %v\n", err)
		os.Exit(1)
	}

	rows := returns.ComputeReturns(points)

	path := "data/parquet/rolling_returns/119063.parquet"

	err = returns.WriteRollingReturns(path, rows)
	if err != nil {
		fmt.Fprintf(os.Stderr, "backFill: Error WritingRollingResturns to parquet err -> %v\n", err)
		os.Exit(1)
	}

	// fmt.Printf("count: %d\n", len(points))
	// for i := 0; i < 5 && i < len(points); i++ {
	// 	fmt.Printf("backfill -> points[i].Date is %s and points[i].Nav is %.4f\n", points[i].Date, points[i].Nav)
	// }
	// fmt.Printf("backfill: scheme %d loaded %d NAV points (%s .. %s)\n",
	// 	119063, len(points), points[0].Date, points[len(points)-1].Date)

	start := len(rows) - 10
	if start < 0 {
		start = 0
	}

	// for i := len(rows) - 1; i >= start; i-- {
	// 	row := rows[i]

	// 	if row.Ret1Y == nil {
	// 		fmt.Printf("%s  %.4f  null\n", row.Date, row.Nav)
	// 	} else {
	// 		fmt.Printf("%s  %.4f  %.2f\n", row.Date, row.Nav, *row.Ret1Y)
	// 	}
	// }
}
