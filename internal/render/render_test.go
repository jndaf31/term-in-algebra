package render

import (
	"testing"
)

func TestConcatHorizontal(t *testing.T) {

	tests := []struct {
		name    string
		input   [][]string
		want    string
		wantErr error
	}{
		{
			name: "2x2 sm",
			input: [][]string{
				{
					"1/2",
				},
				{
					" ∙ ",
				},
				{
					"[  9  10 ]",
					"[ 12  13 ]",
				},
				{
					" = ",
				},
				{
					"[ 9/2     5 ]",
					"[   6  13/2 ]",
				},
			},
			want: "1/2 ∙ [  9  10 ] = [ 9/2     5 ]\n      [ 12  13 ]   [   6  13/2 ]",
		},
		{
			name: "2x2 a",
			input: [][]string{
				{
					"[ 1  1 ]",
					"[ 1  1 ]",
				},
				{
					" + ",
				},
				{
					"[  9  10 ]",
					"[ 19  10 ]",
				},
				{
					" = ",
				},
				{
					"[ 10  11 ]",
					"[ 20  11 ]",
				},
			},
			want: "[ 1  1 ] + [  9  10 ] = [ 10  11 ]\n[ 1  1 ]   [ 19  10 ]   [ 20  11 ]",
		},
		{
			name: "3x3 sm",
			input: [][]string{
				{
					"1/2",
				},
				{
					" ∙ ",
				},
				{
					"[  9  10  11 ]",
					"[ 12  13  14 ]",
					"[ 15  16  17 ]",
				},
				{
					" = ",
				},
				{
					"[ 9/2     5  11/2 ]",
					"[   6  13/2    7 ]",
					"[ 15/2    8  17/2 ]",
				},
			},
			want: "      [  9  10  11 ]   [ 9/2     5  11/2 ]\n1/2 ∙ [ 12  13  14 ] = [   6  13/2    7 ]\n      [ 15  16  17 ]   [ 15/2    8  17/2 ]",
		},
		{
			name: "3x3 a",
			input: [][]string{
				{
					"[ 1  1  1 ]",
					"[ 1  1  1 ]",
					"[ 1  1  1 ]",
				},
				{
					" + ",
				},
				{
					"[  9  10      11 ]",
					"[ 19  10  566411 ]",
					"[ 72  10      11 ]",
				},
				{
					" = ",
				},
				{
					"[ 10  11      12 ]",
					"[ 20  11  566412 ]",
					"[ 73  11      12 ]",
				},
			},
			want: "[ 1  1  1 ]   [  9  10      11 ]   [ 10  11      12 ]\n[ 1  1  1 ] + [ 19  10  566411 ] = [ 20  11  566412 ]\n[ 1  1  1 ]   [ 72  10      11 ]   [ 73  11      12 ]",
		},
		{
			name: "tr(2x2)",
			input: [][]string{
				{
					" tr( ",
				},
				{
					"[ 1 1 ]",
					"[ 1 1 ]",
				},
				{
					" )= ",
				},
				{
					"2",
				},
			},
			want: " tr( [ 1 1 ] )= 2\n     [ 1 1 ]",
		},
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {

				got := ConcatHorizontal(tc.input...)

				if got != tc.want {
					t.Errorf("got \n%v\n, want \n%v", got, tc.want)
				}
			},
		)

	}
}
