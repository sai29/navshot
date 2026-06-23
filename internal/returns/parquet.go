package returns

import "github.com/parquet-go/parquet-go"

type ParquetRow struct {
	Date  string   `parquet:"date"`
	Nav   float64  `parquet:"nav"`
	Ret1Y *float64 `parquet:"ret_1y,optional"`
}

func WriteRollingReturns(path string, rows []ReturnRow) error {
	pRows := make([]ParquetRow, len(rows))
	for i, row := range rows {
		pRows[i] = ParquetRow{
			Date:  row.Date,
			Nav:   row.Nav,
			Ret1Y: row.Ret1Y,
		}

	}
	return parquet.WriteFile(path, pRows)
}
