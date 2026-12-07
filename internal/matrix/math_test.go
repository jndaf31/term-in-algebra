package matrix

import (
	"errors"
	"math/big"
	"testing"
)

func TestTable(t *testing.T) {

	tests := []struct {
		name    string
		a, b    Matrix
		want    string
		wantErr error
	}{
		{
			name: "2x2 ints",
			a:    buildTestMatrix(t, []string{"1", "2"}, []string{"3", "4"}),
			b:    buildTestMatrix(t, []string{"4", "3"}, []string{"2", "1"}),
			want: "5 5\n5 5\n",
		},
		{
			name:    "size mismatch",
			a:       buildTestMatrix(t, []string{"1", "2"}),
			b:       buildTestMatrix(t, []string{"4"}, []string{"2"}),
			wantErr: ErrSizeMismatch,
		},
		{
			name: "fractional numbers",
			a:    buildTestMatrix(t, []string{"1/3", "13/63"}, []string{"4/2", "2222/5555"}),
			b:    buildTestMatrix(t, []string{"4/3", "2/63"}, []string{"2", "3333/5555"}),
			want: "5/3 5/21\n4 1\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.a.Add(tc.b)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got error %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.String() != tc.want {
				t.Errorf("got %q, want %q", got.String(), tc.want)
			}
		})
	}

}

func TestTrace(t *testing.T) {

	tests := []struct {
		name    string
		a       Matrix
		want    string
		wantErr error
	}{
		{
			name: "3x3 ints",
			a:    buildTestMatrix(t, []string{"1", "2", "3"}, []string{"4", "5", "6"}, []string{"7", "8", "9"}),
			want: "15",
		},
		{
			name:    "not square",
			a:       buildTestMatrix(t, []string{"1", "2", "3"}, []string{"4", "5", "6"}),
			wantErr: ErrNotSquare,
		},
		{
			name: "2x2 frac",
			a:    buildTestMatrix(t, []string{"1/3", "10/30"}, []string{"4/2", "6/3"}),
			want: "7/3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.a.Trace()
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got error %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.RatString() != tc.want {
				t.Errorf("got %q, want %q", got.RatString(), tc.want)
			}
		})
	}

}

func buildTestMatrix(t *testing.T, rows ...[]string) Matrix {
	t.Helper()
	data := make([][]*big.Rat, len(rows))
	for i, row := range rows {
		data[i] = make([]*big.Rat, len(row))
		for j, s := range row {

			r, ok := new(big.Rat).SetString(s)
			if !ok {
				t.Fatalf("bad number %q at r%d c%d", s, i+1, j+1)
			}
			data[i][j] = r
		}
	}
	m, err := NewMatrix(data)
	if err != nil {
		t.Fatalf("NewMatrix: %v", err)
	}
	return m
}
