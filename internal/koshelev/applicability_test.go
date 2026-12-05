package koshelev_test

import (
	"testing"

	b12 "github.com/consensys/gnark-crypto/ecc/bls12-377"
	b24 "github.com/consensys/gnark-crypto/ecc/bls24-315"
	"github.com/consensys/gnark-crypto/ecc/grumpkin"
)

// Recover the actual twist coefficient from the exported G2 generator.
// Koshelev §2 uses sqrt(b) before it ever calls the cubic radical.
func TestSquareBPrecondition(t *testing.T) {
	_, _, _, p := b12.Generators()
	var b, x3 b12.E2
	x3.Square(&p.X).Mul(&x3, &p.X)
	b.Square(&p.Y).Sub(&b, &x3)
	if b.Legendre() != -1 {
		t.Fatal("unexpected BLS12-377 twist coefficient")
	}
	_, _, _, q := b24.Generators()
	var twist, cube b24.E4
	cube.Square(&q.X).Mul(&cube, &q.X)
	twist.Square(&q.Y).Sub(&twist, &cube)
	if twist.Legendre() != -1 {
		t.Fatal("unexpected BLS24-315 twist coefficient")
	}
	_, g := grumpkin.CurveCoefficients()
	if g.Legendre() != -1 {
		t.Fatal("unexpected Grumpkin coefficient")
	}
}
