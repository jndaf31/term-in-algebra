package parse

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
)

var ErrNonNumericInput = errors.New("non numeric input")
var ErrBlankSlice = errors.New("blank slice")

type InputBuffer struct {
	Buffer []string
}

func (b *InputBuffer) Clear() {
	b.Buffer = nil
}

// BuildMatrix - Appends input slice to current input buffer and returns
// immediately, until termination symbol is detected. Then, slices the buffer
// into a slice of string slices (string matrix). Creates and allocates a matrix
// of the same size but with pointers to big.Rat (rational fractional numbers)
// structs inside. Converts and assigns the string matrix data directly to
// big.Rat types using the .SetString method. Finally, clears the input buffer
// and returns the big.Rat input matrix.
func (b *InputBuffer) BuildMatrix(cIn []string) (matrix.Matrix, error) {
	// Append input to buffer
	b.Buffer = append(b.Buffer, cIn...)

	// Check for matrix termination signal in the input buffer.
	// Since it is not in this loop, return.
	if len(b.Buffer) > 0 &&
		(b.Buffer)[len(b.Buffer)-1] != "///" {
		return matrix.Matrix{}, nil
	}
	toParse := b.Buffer

	b.Clear()

	// Slice finished string matrix.
	strMatrix, err := SliceSlicer(toParse)
	if err != nil {
		return matrix.Matrix{}, err
	}

	// Allocate each element or result matrix in each row
	resMatrix := make([][]*big.Rat, len(strMatrix))
	for i, row := range strMatrix {
		resMatrix[i] = make([]*big.Rat, len(row))
		for j, val := range row {
			// Direct assignment of the string numeric value to fraction.
			r, ok := new(big.Rat).SetString(val)
			if !ok {
				return matrix.Matrix{},
					fmt.Errorf("invalid number, r: %v, c: %v", i+1, j+1)
			}
			resMatrix[i][j] = r
		}
	}

	Matrix, err := matrix.NewMatrix(resMatrix)
	if err != nil {
		return matrix.Matrix{}, err
	}
	return Matrix, nil
}

// SliceSlicer - Slices the input string slices into one slice per row,
// delimited by "|". Creates an 'm * n' matrix of strings with 'n' rows of 'm'
// elements each.
func SliceSlicer(inputSlice []string) ([][]string, error) {
	var stringMatrix [][]string
	var row []string
	if len(inputSlice) == 0 {
		return [][]string{}, fmt.Errorf("%w", ErrBlankSlice)
	}
	for _, val := range inputSlice {
		if val == "|" || val == "///" {
			if len(row) == 0 {
				continue
			}
			// Append the special characters and start the row over
			stringMatrix = append(stringMatrix, row)
			row = nil
		} else {
			row = append(row, val)
		}
	}
	return stringMatrix, nil
}

// CleanInput - Initial input processing. Separates values by whitespace, only
// accepts numeric values, except for "|" which is used as a row separation
// indicator. Creates a slice of numbers and "|" characters equal to n-1 number
// of rows. Ex.: [ 123 1234 | 456 4567 ].
func CleanInput(inputText string) ([]string, error) {
	var outputBuff []string
	inputText = strings.ReplaceAll(inputText, "|", " | ")
	inputText = strings.ReplaceAll(inputText, "///", " /// ")

	for txt := range strings.FieldsSeq(inputText) {
		if txt == "///" {
			outputBuff = append(outputBuff, "///")
			break
		}
		if txt == "|" {
			outputBuff = append(outputBuff, "|")
			continue
		}
		if _, ok := new(big.Rat).SetString(txt); !ok {
			return []string{}, fmt.Errorf("%w: %s", ErrNonNumericInput, txt)
		}
		outputBuff = append(outputBuff, txt)

	}

	return outputBuff, nil
}
