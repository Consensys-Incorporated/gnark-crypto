package bandersnatch

import (
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bls12-381/fr"
)

func TestElligator2IsogenousSum(t *testing.T) {
	u := fr.NewElement(19)
	x, y := mapElligator2(&u)
	var zero, negY fr.Element
	negY.Neg(&y)
	identity := ell2Sum(x, y, x, negY)
	if !identity.IsZero() {
		t.Fatal("sum with inverse must be neutral")
	}
	identity = ell2Sum(zero, zero, zero, zero)
	if !identity.IsZero() {
		t.Fatal("doubling a two-torsion point must be neutral")
	}

	// (0,0) is two-torsion on the long model and disappears after clearing.
	p := ell2Sum(x, y, zero, zero)
	if p.IsZero() || !p.IsInSubGroup() {
		t.Fatal("expected a nonzero prime-order point")
	}
	p.Double(&p)
	twice := ell2Sum(x, y, x, y)
	if !twice.Equal(&p) {
		t.Fatal("source doubling disagrees with target doubling")
	}
}
