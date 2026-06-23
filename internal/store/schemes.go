package store

type Scheme struct {
	code int
	name string
}

// Each parquet row - one fund on one dat, with NAV + rolling returns
// Starting off with 1M/3M/6M/1YR, will add 3YR/5YR later
// Calendar lookback , lookback_target = date - 3 months
// return caculation = (Nav on D / Nav on lookback date) - 1
