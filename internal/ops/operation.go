package ops

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
)

var ErrBadInputCount = errors.New("bad input count")

var OpList = []*Operation{
	&Add,
	&Trace,
}

type Operation struct {
	Name            string
	Definition      string
	Notation        string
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
	Definition:      "Entrywise. Adds two matrices of the same size. Only defined if both matrices have the same dimensions.",
	Notation:        "A + B",
	NumMatrixInputs: 2,
	NumScalarInputs: 0,
	Function: func(mi []matrix.Matrix, si []*big.Rat) (Result, error) {
		return mi[0].Add(mi[1])
	},
}

var Trace = Operation{
	Name:            "trace",
	Definition:      "Sum of the diagonal elements. Only defined for square matrices.",
	Notation:        "tr(A)",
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
