package store

import (
	"context"
	"database/sql"
)

type NavPoint struct {
	Date string
	Nav  float64
}

func LoadNavSeries(ctx context.Context, db *sql.DB, schemeCode int) ([]NavPoint, error) {
	query := `SELECT date, nav FROM nav WHERE scheme_code = ? ORDER BY date`
	args := []any{schemeCode}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var points []NavPoint
	for rows.Next() {
		var p NavPoint
		if err := rows.Scan(&p.Date, &p.Nav); err != nil {
			return nil, err
		}

		points = append(points, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return points, nil
}
