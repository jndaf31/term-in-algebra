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
			name:  "2x2",
			input: [][]string{{"1/2", "1/3"}, {"3543", "4443"}},
			want:  []string{"[  1/2   1/3 ]\n[ 3543  4443 ]"},
		},
		{
			name:  "3x3",
			input: [][]string{{"1/2", "1/3", "5"}, {"3543", "4443", "3"}, {"1111", "11", "1"}},
			want:  []string{"[  1/2   1/3  5 ]\n[ 3543  4443  3 ]\n[ 1111    11  1 ]"},
		},
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {
				var m Matrix

				m = buildTestMatrix(t, tc.input...)
				got := m.SprintLines()

				/*			if tc.wantErr != nil {
								if !errors.Is(err, tc.wantErr) {
									t.Fatalf("got error %v, want %v", err, tc.wantErr)
								}
								return
							}
							if err != nil {
								t.Fatalf("unexpected error: %v", err)
							}*/
				if slices.Equal(got, tc.want) {
					t.Errorf("got %v, want %v", got, tc.want)
				}
			},
		)
	}
}
