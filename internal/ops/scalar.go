package ops

import (
	"math/big"
)

// Scalar - wraps the *big.Rat Scalar results so that they print the same
// as Matrix (RatString())
type Scalar struct{ V *big.Rat }

func (s Scalar) String() string {
	return s.V.RatString()
}

func (s Scalar) BigRat() *big.Rat {
	return s.V
}

func (s Scalar) SprintLines() []string {
	LineList := []string{s.String() + "\n"}
	return LineList
}
