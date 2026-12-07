package ops

import (
	"errors"
	"math/big"
	"testing"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
)

func TestAddRun(t *testing.T) {

	sq := buildTestMatrix(t, []string{"1", "2"}, []string{"3", "4"})

	tests := []struct {
		name    string
		mi      []matrix.Matrix
		si      []*big.Rat
		want    string
		wantErr error
	}{
		{
			name:    "1 mi 0 si",
			mi:      []matrix.Matrix{sq},
			wantErr: ErrBadInputCount,
		},
		{
			name: "2 mi 0 si",
			mi:   []matrix.Matrix{sq, sq},
			want: "2 4\n6 8\n",
		},
		{
			name:    "2 mi 1 si",
			mi:      []matrix.Matrix{sq, sq},
			si:      []*big.Rat{buildScalar(t, "5")},
			wantErr: ErrBadInputCount,
		},
		{
			name:    "2 mi 0 si, size mismatch",
			mi:      []matrix.Matrix{sq, buildTestMatrix(t, []string{"1"}, []string{"2"})},
			wantErr: matrix.ErrSizeMismatch,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Add.Run(tc.mi, tc.si)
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

func buildScalar(t *testing.T, val string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(val)
	if !ok {
		t.Fatalf("non numeric string, can't convert: %s", val)
	}
	return r
}

func buildTestMatrix(t *testing.T, rows ...[]string) matrix.Matrix {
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
	m, err := matrix.NewMatrix(data)
	if err != nil {
		t.Fatalf("NewMatrix: %v", err)
	}
	return m
}
