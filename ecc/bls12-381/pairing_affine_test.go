package bls12381

import "testing"

func TestLargePairProduct(t *testing.T) {
	_, _, p, q := Generators()
	var ps [32]G1Affine
	var qs [32]G2Affine
	for i := range ps {
		ps[i] = p
		qs[i] = q
		p.Double(&p)
		q.Double(&q)
	}
	check := func() {
		t.Helper()
		raw, err := MillerLoop(ps[:], qs[:])
		if err != nil {
			t.Fatal(err)
		}
		want := FinalExponentiation(&raw)
		got, err := Pair(ps[:], qs[:])
		if err != nil || !got.Equal(&want) {
			t.Fatal("pair product differs from reduced projective loop", err)
		}
	}
	check()
	ps[7].SetInfinity()
	check()
	qs[5].SetInfinity()
	check()
	if _, err := Pair(ps[:], qs[1:]); err == nil {
		t.Fatal("accepted mismatched lengths")
	}
}
