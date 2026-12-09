package matrix

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"
)

var ErrRowSizeMatch = errors.New("rows have different sizes, need to match")
var ErrEmptyDataMatrix = errors.New("data block empty, cannot create matrix")

type Matrix struct {
	data [][]*big.Rat
	rows int
	cols int
}

func (m Matrix) Rows() int {
	return m.rows
}

func (m Matrix) Cols() int {
	return m.cols
}

// GetColWidth - Calculates maximum width in matrix
func (m Matrix) GetColWidth() []int {
	colWidth := make([]int, m.Cols())

	for _, row := range m.data {
		for j, val := range row {
			if w := utf8.RuneCountInString(val.RatString()); w > colWidth[j] {
				colWidth[j] = w
			}
		}
	}
	return colWidth
}

// String - Implements fmt.Stringer interface, convert matrix to string.
func (m Matrix) String() string {
	var sb strings.Builder

	for _, row := range m.data {
		for j, val := range row {
			if j > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(val.RatString())
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// SprintLines - Format and pad each matrix line for printing.
func (m Matrix) SprintLines() []string {
	widths := m.GetColWidth()
	var LineList []string
	var sb strings.Builder
	for i, row := range m.data {
		sb.Reset()

		if m.rows == 1 {
			sb.WriteString("[ ")
		} else {
			if i == 0 {
				sb.WriteString("┌ ")
			} else if i == m.rows-1 {
				sb.WriteString("└ ")
			} else {
				sb.WriteString("│ ")
			}
		}

		for j, val := range row {
			if j > 0 {
				sb.WriteString("  ")
			}
			s := val.RatString()
			sb.WriteString(strings.Repeat(" ", widths[j]-utf8.RuneCountInString(s)))
			sb.WriteString(s)
		}
		if m.rows == 1 {
			sb.WriteString(" ]")
		} else {
			if i == 0 {
				sb.WriteString(" ┐")
			} else if i == m.rows-1 {
				sb.WriteString(" ┘")
			} else {
				sb.WriteString(" │")
			}
		}
		LineList = append(LineList, sb.String())
	}
	return LineList
}

// PrintMatrix - prints the formatted matrix to the console.
func (m Matrix) PrintMatrix() {
	for _, l := range m.SprintLines() {
		fmt.Println(l)
	}
}

// GetData - return a copy of the data block (equivalent to applying .GetValue() to every element)
func (m Matrix) GetData() [][]*big.Rat {
	var dataBlock = make([][]*big.Rat, m.rows)
	for i, row := range m.data {
		dataBlock[i] = make([]*big.Rat, m.cols)
		for j := range row {
			dataBlock[i][j] = m.GetValue(i, j)
		}
	}
	return dataBlock
}

// GetValue - Returns the numeric value of the element ar (row, col).
func (m Matrix) GetValue(row, col int) *big.Rat {
	return new(big.Rat).Set(m.data[row][col])
}

// NewMatrix - Returns a new Matrix object with the given values assigned to it.
func NewMatrix(data [][]*big.Rat) (Matrix, error) {
	if len(data) == 0 || len(data[0]) == 0 {
		return Matrix{},
			fmt.Errorf("%w", ErrEmptyDataMatrix)
	}

	// Check if all the rows have the same number of elements in the matrix and make a copy
	copyBlock := make([][]*big.Rat, len(data))
	for i, row := range data {
		if len(row) != len(data[0]) {
			return Matrix{}, fmt.Errorf("%w", ErrRowSizeMatch)
		}
		copyBlock[i] = make([]*big.Rat, len(row))
		for j, val := range row {
			if val == nil {
				return Matrix{}, fmt.Errorf("nil value in new matrix: r%v c%v", i+1, j+1)
			}
			copyBlock[i][j] = new(big.Rat).Set(val)
		}
	}
	return Matrix{
		copyBlock,
		len(data),
		len(data[0]),
	}, nil
}
