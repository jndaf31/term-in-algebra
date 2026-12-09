package matrix

import (
	"slices"
	"testing"
)

func TestSprintLines(t *testing.T) {

	tests := []struct {
		name    string
		input   [][]string
		want    []string
		wantErr error
	}{
		{
			name:  "1x1",
			input: [][]string{{"1/2"}},
			want:  []string{"[ 1/2 ]"},
		},
		{
			name:  "1x2",
			input: [][]string{{"1/2", "0.5"}},
			want:  []string{"[ 1/2  1/2 ]"},
		},
		{
			name:  "2x2",
			input: [][]string{{"1/2", "1/3"}, {"3543", "4443"}},
			want:  []string{"┌  1/2   1/3 ┐", "└ 3543  4443 ┘"},
		},
		{
			name:  "3x3",
			input: [][]string{{"1/2", "1/3", "5"}, {"3543", "4443", "3"}, {"1111", "11", "1"}},
			want:  []string{"┌  1/2   1/3  5 ┐", "│ 3543  4443  3 │", "└ 1111    11  1 ┘"},
		},
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {
				var m Matrix

				m = buildTestMatrix(t, tc.input...)
				got := m.SprintLines()

				if !slices.Equal(got, tc.want) {
					t.Errorf("got %v, want %v", got, tc.want)
				}
			},
		)
	}
}
