package matrix

import (
	"errors"
	"fmt"
	"math/big"
)

var ErrSizeMismatch = errors.New("matrix sizes differ")
var ErrNotSquare = errors.New("matrix is not square")

// Add - Addition op method, returns m+b, error if size mismatch.
func (m Matrix) Add(b Matrix) (Matrix, error) {

	if m.cols != b.cols || m.rows != b.rows {
		return Matrix{}, fmt.Errorf("%w: got %dx%d and %dx%d", ErrSizeMismatch, m.rows, m.cols, b.rows, b.cols)
	}

	res := Matrix{make([][]*big.Rat, m.rows), m.rows, m.cols}
	for i := range res.data {
		res.data[i] = make([]*big.Rat, m.cols)
	}

	for i, row := range m.data {
		for j := range row {
			res.data[i][j] = new(big.Rat).Add(m.data[i][j], b.data[i][j])
		}
	}

	return res, nil
}

// ScalarMultiply - Multiply every entry of the matrix by a scaler, returns the modified matrix.
func (m Matrix) ScalarMultiply(c *big.Rat) Matrix {

	res := Matrix{make([][]*big.Rat, m.rows), m.rows, m.cols}
	for i := range res.data {
		res.data[i] = make([]*big.Rat, m.cols)
	}

	for i, row := range m.data {
		for j := range row {
			res.data[i][j] = new(big.Rat).Mul(m.data[i][j], c)
		}
	}

	return res
}

// Trace - Sum of the diagonal entries, error on non-square matrices.
func (m Matrix) Trace() (*big.Rat, error) {
	if m.rows != m.cols {
		return nil, fmt.Errorf("%w: got %dx%d", ErrNotSquare, m.rows, m.cols)
	}

	res := new(big.Rat)
	for i := range m.data {
		res.Add(res, m.data[i][i])
	}

	return res, nil
}
