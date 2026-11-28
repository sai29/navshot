package returns

import (
	"math"
	"navshot/internal/store"
	"os"
	"path/filepath"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestComputeREturns_Empty(t *testing.T) {
	got := ComputeReturns(nil)
	if len(got) != 0 {
		t.Fatalf("want empty slice, got %d rows", len(got))
	}
}

func TestComputeReturns_oneMonth(t *testing.T) {

	points := []store.NavPoint{
		{Date: "2024-01-31", Nav: 101.4},
		{Date: "2024-03-01", Nav: 105.9},
	}

	rows := ComputeReturns(points)
	if len(rows) != 2 {
		t.Fatalf("want 2 rows, got %d", len(rows))
	}

	if rows[0].Ret1M != nil {
		t.Fatalf("first row Ret1M: want nil, not %v", *rows[0].Ret1M)
	}

}

func TestComputeRetruns_Table(t *testing.T) {
	tests := []struct {
		name       string
		points     []store.NavPoint
		wantLen    int
		wantLast1M *float64
	}{
		{
			name:    "empty",
			points:  nil,
			wantLen: 0,
		},
		{
			name: "one month gain",
			points: []store.NavPoint{
				{Date: "2024-01-31", Nav: 100},
				{Date: "2024-03-01", Nav: 110},
			},
			wantLen:    2,
			wantLast1M: floatPtr(10),
		},
		{
			name: "one month loss",
			points: []store.NavPoint{
				{Date: "2024-01-31", Nav: 100},
				{Date: "2024-03-01", Nav: 90},
			},
			wantLen:    2,
			wantLast1M: floatPtr(-10),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			rows := ComputeReturns(tt.points)
			if len(rows) != tt.wantLen {
				t.Fatalf("len: want %d, got %d", tt.wantLen, len(rows))
			}

			if tt.wantLen == 0 {
				return
			}

			got := rows[len(rows)-1].Ret1M
			if tt.wantLast1M == nil {
				if got != nil {
					t.Fatalf("Ret1M: want nil, got %v", *got)
				}
				return
			}

			if got == nil {
				t.Fatal("Ret1M: want non-nil")
			}

			if !almostEqual(*got, *tt.wantLast1M) {
				t.Fatalf("Ret1m: want %v, got %v", *tt.wantLast1M, *got)
			}
		})
	}
}

func TestWriteRollingReturns_Atomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "119063.parquet")

	rows := []ReturnRow{
		{Date: "2024-03-01", Nav: 110, Ret1M: floatPtr(10)},
	}

	if err := WriteRollingReturns(path, rows); err != nil {
		t.Fatalf("WriteRollingReturns: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("final file empty")
	}

	if info.Size() == 0 {
		t.Fatal("final file empty")
	}

	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("tmp file should be gone, err=%v", err)
	}
}

func floatPtr(v float64) *float64 { return &v }
