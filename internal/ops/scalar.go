package ops

import (
	"fmt"
	"math/big"
)

// Scalar - wraps the *big.Rat Scalar results so that they print the same
// as Matrix (RatString())
type Scalar struct{ v *big.Rat }

func NewScalar(i string) (Scalar, error) {
	if v, ok := new(big.Rat).SetString(i); ok {
		return Scalar{v}, nil
	}
	return Scalar{}, fmt.Errorf("error setting scalar: %v non numeric", i)
}

func (s Scalar) GetScalar() *big.Rat {
	return new(big.Rat).Set(s.v)
}

func (s Scalar) String() string {
	return s.v.RatString()
}

func (s Scalar) SprintLines() []string {
	LineList := []string{s.String()}
	return LineList
}
