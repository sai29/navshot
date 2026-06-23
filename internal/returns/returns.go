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
}

func Compute1Y(points []store.NavPoint) []ReturnRow {
	if len(points) == 0 {
		return []ReturnRow{}
	}
	results := make([]ReturnRow, len(points))
	j := 0
	for i := 0; i < len(points); i++ {
		date, err := time.Parse("2006-01-02", points[i].Date)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Compute1Y err -> date parsing failed for %v\n", points[i].Date)
			results[i] = ReturnRow{Date: points[i].Date, Nav: points[i].Nav, Ret1Y: nil}
			continue
		}
		target := date.AddDate(-1, 0, 0)
		targetStr := target.Format("2006-01-02")
		for j+1 < len(points) && points[j+1].Date <= targetStr {
			j++
		}

		row := ReturnRow{
			Date: points[i].Date,
			Nav:  points[i].Nav,
		}

		if points[j].Date <= targetStr && points[j].Nav != 0 {
			ret := (points[i].Nav/points[j].Nav - 1) * 100
			row.Ret1Y = &ret
		}
		// else Ret1Y stays nil (zero value for *float64)

		results[i] = row

	}
	return results
}
