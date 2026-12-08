package render

import (
	"testing"
)

func TestConcatHorizontal(t *testing.T) {

	tests := []struct {
		name    string
		op      string
		input   [][]string
		want    string
		wantErr error
	}{
		{
			name: "2x2 sm",
			op:   "scalar multiply",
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
			op:   "add",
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
			op:   "scalar multiply",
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
			op:   "add",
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
	}
	for _, tc := range tests {
		t.Run(
			tc.name, func(t *testing.T) {
				/*				if tc.op == "scalar multiply" {
									var sa1 ops.Scalar
									var ma1, ra matrix.Matrix
									var oa1, oa2 ops.Operator
									oa1.S = tc.input[1][0]
									oa2.S = tc.input[3][0]
									sa1.V, _ = new(big.Rat).SetString(tc.input[0][0])
									ma1 = buildTestMatrix(t, tc.input[2]...)
									ra = buildTestMatrix(t, tc.input[4]...)

									b = [][]string{
										sa1.SprintLines(), oa1.SprintLines(), ma1.SprintLines(), oa2.SprintLines(), ra.SprintLines(),
									}
								} else if tc.op == "add" {
									var msm1, msm2, rsm matrix.Matrix
									var osm1, osm2 ops.Operator
									osm1.S = tc.input[1][0]
									osm2.S = tc.input[3][0]
									msm1 = buildTestMatrix(t, tc.input[0]...)
									msm2 = buildTestMatrix(t, tc.input[2]...)
									rsm = buildTestMatrix(t, tc.input[4]...)

									b = [][]string{
										msm1.SprintLines(), osm1.SprintLines(), msm2.SprintLines(), osm2.SprintLines(),
										rsm.SprintLines(),
									}
								}*/

				got := ConcatHorizontal(tc.input...)

				/*			if tc.wantErr != nil {
								if !errors.Is(err, tc.wantErr) {
									t.Fatalf("got error %v, want %v", err, tc.wantErr)
								}
								return
							}
							if err != nil {
								t.Fatalf("unexpected error: %v", err)
							}*/
				if got != tc.want {
					t.Errorf("got \n%v\n, want \n%v", got, tc.want)
				}
			},
		)

	}
}
