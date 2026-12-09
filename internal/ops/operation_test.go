package ops

import (
	"errors"
	"math/big"
	"testing"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
)

func TestRun(t *testing.T) {

	sq := buildTestMatrix(t, []string{"1", "2"}, []string{"3", "4"})

	tests := []struct {
		op      Operation
		name    string
		mi      []matrix.Matrix
		si      []Scalar
		want    string
		wantErr error
	}{
		{
			op:      Add,
			name:    "1 mi 0 si add",
			mi:      []matrix.Matrix{sq},
			wantErr: ErrBadInputCount,
		},
		{
			op:   Add,
			name: "2 mi 0 si add",
			mi:   []matrix.Matrix{sq, sq},
			want: "2 4\n6 8\n",
		},
		{
			op:      Add,
			name:    "2 mi 1 si add",
			mi:      []matrix.Matrix{sq, sq},
			si:      []Scalar{buildScalar(t, "5")},
			wantErr: ErrBadInputCount,
		},
		{
			op:      Add,
			name:    "2 mi 0 si, size mismatch",
			mi:      []matrix.Matrix{sq, buildTestMatrix(t, []string{"1"}, []string{"2"})},
			wantErr: matrix.ErrSizeMismatch,
		},
		{
			op:   Trace,
			name: "1 mi 0 si trace",
			mi: []matrix.Matrix{
				buildTestMatrix(
					t, []string{"1", "2", "3"}, []string{"4", "5", "6"}, []string{"7", "8", "9"},
				),
			},
			want: "15",
		},
		{
			op:      Trace,
			name:    "1 mi 0 si trace nonsquare",
			mi:      []matrix.Matrix{buildTestMatrix(t, []string{"1", "2", "3"}, []string{"4", "5", "6"})},
			wantErr: matrix.ErrNotSquare,
		},
		{
			op:   ScalarMultiply,
			name: "1 mi 1 si ScalarMultiply",
			mi: []matrix.Matrix{
				buildTestMatrix(
					t, []string{"1", "2", "3"}, []string{"4", "5", "6"}, []string{"7", "8", "9"},
				),
			},
			si:   []Scalar{buildScalar(t, "2")},
			want: "2 4 6\n8 10 12\n14 16 18\n",
		},
		{
			op:   ScalarMultiply,
			name: "1 mi 1 si ScalarMultiply nonsquare",
			mi:   []matrix.Matrix{buildTestMatrix(t, []string{"1", "2", "3"}, []string{"4", "5", "6"})},
			si:   []Scalar{buildScalar(t, "2")},
			want: "2 4 6\n8 10 12\n",
		},
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {

				got, err := tc.op.Run(tc.mi, tc.si)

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
			},
		)
	}

}

func buildScalar(t *testing.T, val string) Scalar {
	t.Helper()
	r, ok := new(big.Rat).SetString(val)
	if !ok {
		t.Fatalf("non numeric string, can't convert: %s", val)
	}
	return Scalar{V: r}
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
