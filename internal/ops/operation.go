package ops

import (
	"errors"
	"fmt"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
	"github.com/jndaf31/term-in-algebra/internal/render"
)

var ErrBadInputCount = errors.New("bad input count")

var OpList = []*Operation{
	&Add,
	&ScalarMultiply,
	&Trace,
}

type Operation struct {
	Name            string
	Definition      string
	Notation        string
	NumMatrixInputs int
	NumScalarInputs int
	Function        func([]matrix.Matrix, []Scalar) (Result, error)
	DisplayFunc     func([]matrix.Matrix, []Scalar, Result) string
}

func (o Operation) Run(mi []matrix.Matrix, si []Scalar) (Result, error) {
	if len(mi) != o.NumMatrixInputs || len(si) != o.NumScalarInputs {
		return nil, fmt.Errorf(
			"%w: %s needs %d/%d matrix/scalar inputs, got %d/%d", ErrBadInputCount, o.Name, o.NumMatrixInputs,
			o.NumScalarInputs, len(mi), len(si),
		)
	}
	return o.Function(mi, si)
}

var Add = Operation{
	Name:            "add",
	Definition:      "Adds two matrices of the same size, entry by entry. Only defined if both matrices have the same dimensions.",
	Notation:        "A + B",
	NumMatrixInputs: 2,
	NumScalarInputs: 0,
	Function: func(mi []matrix.Matrix, si []Scalar) (Result, error) {
		return mi[0].Add(mi[1])
	},
	DisplayFunc: func(mi []matrix.Matrix, si []Scalar, res Result) string {
		return render.ConcatHorizontal(
			mi[0].SprintLines(),
			PlusOperator().SprintLines(),
			mi[1].SprintLines(),
			EqualsOperator().SprintLines(),
			res.SprintLines(),
		)
	},
}

var ScalarMultiply = Operation{
	Name:            "scalar multiply",
	Definition:      "Multiply every entry by the Scalar c.",
	Notation:        "c ∙ A",
	NumMatrixInputs: 1,
	NumScalarInputs: 1,
	Function: func(mi []matrix.Matrix, si []Scalar) (Result, error) {
		return mi[0].ScalarMultiply(si[0].V), nil
	},
	DisplayFunc: func(mi []matrix.Matrix, si []Scalar, res Result) string {
		return render.ConcatHorizontal(
			si[0].SprintLines(),
			ScalarMultiplyOperator().SprintLines(),
			mi[0].SprintLines(),
			EqualsOperator().SprintLines(),
			res.SprintLines(),
		)
	},
}

var Trace = Operation{
	Name:            "trace",
	Definition:      "Sum of the diagonal elements. Only defined for square matrices.",
	Notation:        "tr(A)",
	NumMatrixInputs: 1,
	NumScalarInputs: 0,
	Function: func(mi []matrix.Matrix, si []Scalar) (Result, error) {
		v, err := mi[0].Trace()
		if err != nil {
			return nil, err
		}
		return Scalar{v}, nil
	},
	DisplayFunc: func(mi []matrix.Matrix, si []Scalar, res Result) string {
		return render.ConcatHorizontal(
			TraceOperator().SprintLines(),
			mi[0].SprintLines(),
			RParenOperator().SprintLines(),
			EqualsOperator().SprintLines(),
			res.SprintLines(),
		)
	},
}
