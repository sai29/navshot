package returns

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/parquet-go/parquet-go"
)

const DefaultRollingReturnsDir = "data/parquet/rolling_returns"

type ParquetRow struct {
	Date  string   `parquet:"date"`
	Nav   float64  `parquet:"nav"`
	Ret1Y *float64 `parquet:"ret_1y,optional"`
	Ret6M *float64 `parquet:"ret_6m,optional"`
	Ret3M *float64 `parquet:"ret_3m,optional"`
	Ret1M *float64 `parquet:"ret_1m,optional"`
}

func WriteRollingReturns(path string, rows []ReturnRow) error {
	pRows := make([]ParquetRow, len(rows))
	for i, row := range rows {
		pRows[i] = ParquetRow{
			Date:  row.Date,
			Nav:   row.Nav,
			Ret1Y: row.Ret1Y,
			Ret6M: row.Ret6M,
			Ret3M: row.Ret3M,
			Ret1M: row.Ret1M,
		}
	}

	tmp := path + ".tmp"
	if err := parquet.WriteFile(tmp, pRows); err != nil {
		return fmt.Errorf("write temp parquet: %w", err)
	}

	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename parquet: %w", err)
	}

	return nil
}

func RollingReturnsPath(dir string, schemeCode int) string {
	return filepath.Join(dir, fmt.Sprintf("%d.parquet", schemeCode))
}
