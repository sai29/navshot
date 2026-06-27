package store

import (
	"context"
	"database/sql"
)

type Scheme struct {
	Code int
	Name string
}

// Each parquet row - one fund on one dat, with NAV + rolling returns
// Starting off with 1M/3M/6M/1YR, will add 3YR/5YR later
// Calendar lookback , lookback_target = date - 3 months
// return caculation = (Nav on D / Nav on lookback date) - 1
func ListSchemes(ctx context.Context, db *sql.DB) ([]Scheme, error) {
	query := `SELECT scheme_code, scheme_name FROM schemes ORDER BY scheme_code`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var schemes []Scheme
	for rows.Next() {
		var s Scheme
		if err := rows.Scan(&s.Code, &s.Name); err != nil {
			return nil, err
		}
		schemes = append(schemes, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return schemes, nil
}
