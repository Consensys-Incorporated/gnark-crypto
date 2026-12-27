package bls12381

import (
	"github.com/consensys/gnark-crypto/ecc/bls12-381/fp"
	"github.com/consensys/gnark-crypto/ecc/bls12-381/fr"
	"math/big"
	"testing"
)

// A match in the trace quotient allows six Frobenius exponents, not just one.
func TestTraceExponents(t *testing.T) {
	p := fp.Modulus()
	one := big.NewInt(1)
	s := new(big.Int).Neg(new(big.Int).SetUint64(15132376222941642752))
	pow := func(a *big.Int, n int64) *big.Int { return new(big.Int).Exp(a, big.NewInt(n), nil) }
	N := new(big.Int).Sub(pow(p, 4), pow(p, 2))
	N.Add(N, one)
	a := pow(new(big.Int).Sub(s, one), 2)
	a.Mul(a, new(big.Int).Add(s, p))
	left := new(big.Int).Mul(a, pow(s, 2))
	right := new(big.Int).Mul(a, pow(p, 4))
	right.Add(right, big.NewInt(3))
	for j := int64(0); j < 6; j++ {
		e := new(big.Int).Mul(right, pow(p, 2*j))
		e.Add(e, left)
		want := one
		if j == 0 {
			want = new(big.Int).Quo(N, fr.Modulus())
		}
		if new(big.Int).GCD(nil, nil, N, e).Cmp(want) != 0 {
			t.Fatalf("unexpected kernel for orbit %d", j)
		}
	}
}
func TestTracePairingCheck(t *testing.T) {
	_, _, p, q := Generators()
	var p2 G1Affine
	var q2 G2Affine
	p2.Double(&p).Neg(&p2)
	q2.Double(&q)
	ps := []G1Affine{p2, p}
	qs := []G2Affine{q, q2}
	lines := [][2][len(LoopCounter) - 1]LineEvaluationAff{PrecomputeLines(q), PrecomputeLines(q2)}
	for _, want := range []bool{true, false} {
		ok, err := PairingCheck(ps, qs)
		if err != nil || ok != want {
			t.Fatalf("variable check: %v %v", ok, err)
		}
		ok, err = PairingCheckFixedQ(ps, lines)
		if err != nil || ok != want {
			t.Fatalf("prepared check: %v %v", ok, err)
		}
		ps[0].Neg(&ps[0])
	}
	var f GT
	if finalExpCheck(&f) {
		t.Fatal("accepted zero")
	}
	f.SetOne()
	if !finalExpCheck(&f) {
		t.Fatal("rejected one")
	}
	// Raising an arbitrary field element to r gives an input with trivial reduced power.
	for j := uint64(1); j <= 12; j++ {
		f.SetOne()
		f.C1.B0.A0.SetUint64(j)
		f.C1.B1.A1.SetUint64(j + 1)
		var valid GT
		valid.Exp(f, fr.Modulus())
		if !finalExpCheck(&valid) {
			t.Fatal("rejected r-th power", j)
		}
		full := FinalExponentiation(&f)
		if finalExpCheck(&f) != full.IsOne() {
			t.Fatal("mismatch", j)
		}
	}
}
