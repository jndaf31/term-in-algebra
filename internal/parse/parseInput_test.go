package parse

import (
	"errors"
	"slices"
	"testing"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
)

func TestCleanInput(t *testing.T) {

	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr error
	}{
		{
			name:  "1 2 3",
			input: "1 2 3",
			want:  []string{"1", "2", "3"},
		},
		{
			name:  "1 2|3 4",
			input: "1 2|3 4",
			want:  []string{"1", "2", "|", "3", "4"},
		},
		{
			name:  "1 2 | 3 4 ///",
			input: "1 2 | 3 4 ///",
			want:  []string{"1", "2", "|", "3", "4", "///"},
		},
		{
			name:  "1 2///3 4",
			input: "1 2///3 4",
			want:  []string{"1", "2", "///"},
		},
		{
			name:  "1/2 0.5 -3",
			input: "1/2 0.5 -3",
			want:  []string{"1/2", "0.5", "-3"},
		},
		{
			name:  "empty",
			input: "",
			want:  []string{},
		},
		{
			name:  "only spaces",
			input: "   ",
			want:  []string{},
		},
		{
			name:    "1 x 3",
			input:   "1 x 3",
			wantErr: ErrNonNumericInput,
		},
		{
			name:    "x///",
			input:   "x///",
			wantErr: ErrNonNumericInput,
		},
		{
			name:  "||",
			input: "||",
			want:  []string{"|", "|"},
		},
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {

				got, err := CleanInput(tc.input)

				if tc.wantErr != nil {
					if !errors.Is(err, tc.wantErr) {
						t.Fatalf("got error %v, want %v", err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !slices.Equal(got, tc.want) {
					t.Errorf("got %v, want %v", got, tc.want)
				}
			},
		)
	}
}

func TestSliceSlicer(t *testing.T) {

	tests := []struct {
		name    string
		input   []string
		want    [][]string
		wantErr error
	}{
		{
			name:  "[]string{1, 2, |, 3, 4, ///}",
			input: []string{"1", "2", "|", "3", "4", "///"},
			want:  [][]string{{"1", "2"}, {"3", "4"}},
		},
		{
			name:  "[]string{|, 1, ///}",
			input: []string{"|", "1", "///"},
			want:  [][]string{{"1"}},
		},
		{
			name:  "[]string{1, |, |, 2, ///}",
			input: []string{"1", "|", "|", "2", "///"},
			want:  [][]string{{"1"}, {"2"}},
		},
		{
			name:  "[]string{1, |, ///}",
			input: []string{"1", "|", "///"},
			want:  [][]string{{"1"}},
		},
		{
			name:  "[]string{///}",
			input: []string{"///"},
			want:  [][]string{},
		},
		{
			name:    "[]string{}",
			input:   []string{},
			wantErr: ErrBlankSlice,
		},
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {

				got, err := SliceSlicer(tc.input)

				if tc.wantErr != nil {
					if !errors.Is(err, tc.wantErr) {
						t.Fatalf("got error %v, want %v", err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !slices.EqualFunc(
					got, tc.want, func(e1 []string, e2 []string) bool {
						return slices.Equal(e1, e2)
					},
				) {
					t.Errorf("got %v, want %v", got, tc.want)
				}
			},
		)
	}

}

func TestBuildMatrix(t *testing.T) {

	var buffer InputBuffer

	tests := []struct {
		name     string
		input    []string
		want     string
		wantBuff []string
		wantErr  error
	}{
		{
			name:     "[]string{1 2 |}",
			input:    []string{"1 2 |"},
			want:     "",
			wantBuff: []string{"1", "2", "|"},
		},
		{
			name:     "[]string{1 2 |, 3 4 ///}",
			input:    []string{"1 2 |", "3 4 ///"},
			want:     "1 2\n3 4\n",
			wantBuff: []string{},
		},
		{
			name:     "[]string{1 2 |, 3 ///}",
			input:    []string{"1 2 |", "3 ///"},
			wantErr:  matrix.ErrRowSizeMatch,
			wantBuff: []string{},
		},
		{
			name:     "[]string{///}",
			input:    []string{"///"},
			wantErr:  matrix.ErrEmptyDataMatrix,
			wantBuff: []string{},
		},
		{
			name:     "[]string{1/2 0.5 ///}",
			input:    []string{"1/2 0.5 ///"},
			want:     "1/2 1/2\n",
			wantBuff: []string{},
		},
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {
				buffer.Clear()

				for i, l := range tc.input {
					res, e := CleanInput(l)
					if e != nil {
						t.Fatalf("CleanInput error")
					}
					got, err := buffer.BuildMatrix(res)
					if i < len(tc.input)-1 {
						continue
					}

					if !slices.Equal(buffer.Buffer, tc.wantBuff) {
						t.Errorf("got buffer %q, want %q", buffer, tc.wantBuff)
					}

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

				}
			},
		)
	}

}
