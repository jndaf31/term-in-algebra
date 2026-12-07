package ops

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
)

var ErrBadInputCount = errors.New("bad input count")

type Operation struct {
	Name            string
	Description     string
	NumMatrixInputs int
	NumScalarInputs int
	Function        func([]matrix.Matrix, []*big.Rat) (Result, error)
}

type Result interface {
	String() string
}

func (o Operation) Run(mi []matrix.Matrix, si []*big.Rat) (Result, error) {
	if len(mi) != o.NumMatrixInputs || len(si) != o.NumScalarInputs {
		return nil, fmt.Errorf("%w: %s needs %d/%d matrix/scalar inputs, got %d/%d", ErrBadInputCount, o.Name, o.NumMatrixInputs, o.NumScalarInputs, len(mi), len(si))
	}
	return o.Function(mi, si)
}

var Add = Operation{
	Name:            "add",
	Description:     "Adds two matrices of the same size.",
	NumMatrixInputs: 2,
	NumScalarInputs: 0,
	Function: func(mi []matrix.Matrix, si []*big.Rat) (Result, error) {
		return mi[0].Add(mi[1])
	},
}

var Trace = Operation{
	Name:            "trace",
	Description:     "Sums the values of the diagonal elements of a square matrix.",
	NumMatrixInputs: 1,
	NumScalarInputs: 0,
	Function: func(mi []matrix.Matrix, si []*big.Rat) (Result, error) {
		v, err := mi[0].Trace()
		if err != nil {
			return nil, err
		}
		return scalar{v}, nil
	},
}
