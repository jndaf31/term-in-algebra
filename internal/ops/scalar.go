package ops

import (
	"math/big"
)

// scalar - wraps the *big.Rat scalar results so that they print the same
// as Matrix (RatString())
type scalar struct{ v *big.Rat }

func (s scalar) String() string {
	return s.v.RatString()
}
