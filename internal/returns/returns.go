package returns

import (
	"fmt"
	"navshot/internal/store"
	"os"
	"time"
)

type ReturnRow struct {
	Date  string
	Nav   float64
	Ret1Y *float64
	Ret6M *float64
	Ret3M *float64
	Ret1M *float64
}

func ComputeReturns(points []store.NavPoint) []ReturnRow {
	if len(points) == 0 {
		return []ReturnRow{}
	}
	results := make([]ReturnRow, len(points))
	j1M, j3M, j6M, j1Y := 0, 0, 0, 0
	for i := 0; i < len(points); i++ {
		date, err := time.Parse("2006-01-02", points[i].Date)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ComputeReturns err -> date parsing failed for %v\n", points[i].Date)
			results[i] = ReturnRow{Date: points[i].Date, Nav: points[i].Nav, Ret1Y: nil}
			continue
		}
		oneMonthTarget := date.AddDate(0, -1, 0)
		threeMonthTarget := date.AddDate(0, -3, 0)
		sixMonthTarget := date.AddDate(0, -6, 0)
		oneYearTarget := date.AddDate(-1, 0, 0)

		oneMonthTargetStr := oneMonthTarget.Format("2006-01-02")
		threeMonthTargetStr := threeMonthTarget.Format("2006-01-02")
		sixMonthTargetStr := sixMonthTarget.Format("2006-01-02")
		oneYearTargetStr := oneYearTarget.Format("2006-01-02")

		for j1M+1 < len(points) && points[j1M+1].Date <= oneMonthTargetStr {
			j1M++
		}

		for j3M+1 < len(points) && points[j3M+1].Date <= threeMonthTargetStr {
			j3M++
		}

		for j6M+1 < len(points) && points[j6M+1].Date <= sixMonthTargetStr {
			j6M++
		}

		for j1Y+1 < len(points) && points[j1Y+1].Date <= oneYearTargetStr {
			j1Y++
		}
		row := ReturnRow{
			Date: points[i].Date,
			Nav:  points[i].Nav,
		}

		row.Ret1M = retAt(points, i, j1M, oneMonthTargetStr)
		row.Ret3M = retAt(points, i, j3M, threeMonthTargetStr)
		row.Ret6M = retAt(points, i, j6M, sixMonthTargetStr)
		row.Ret1Y = retAt(points, i, j1Y, oneYearTargetStr)

		results[i] = row

	}
	return results
}

func retAt(points []store.NavPoint, i, j int, targetStr string) *float64 {
	if points[j].Date <= targetStr && points[j].Nav != 0 {
		v := (points[i].Nav/points[j].Nav - 1) * 100
		return &v
	}
	return nil
}
