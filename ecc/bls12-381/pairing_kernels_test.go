package bls12381

import "testing"

func TestSparsePairingKernels(t *testing.T) {
	_, _, p, q := Generators()
	x, err := MillerLoop([]G1Affine{p}, []G2Affine{q})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []E2{{}, x.C0.B1, x.C1.B2} {
		var line GT
		line.C0.B0 = c
		line.C0.B1 = x.C1.B1
		line.C1.B1.SetOne()
		var want GT
		want.Mul(&x, &line)
		got := x
		got.MulBy01(&line.C0.B0, &line.C0.B1)
		if !got.Equal(&want) {
			t.Fatal("normalized line")
		}
		h0, h1 := line.C0.B0, line.C0.B1
		h0.Halve()
		h1.Halve()
		got = x
		got.MulBy01Half(&h0, &h1)
		if !got.Equal(&want) {
			t.Fatal("pre-halved line")
		}
		want.Mul(&want, &x)
		got = x
		got.SquareLine(&h0, &h1)
		if !got.Equal(&want) {
			t.Fatal("square and line")
		}
		line.C1.B1 = c
		want.Mul(&x, &line)
		got = x
		got.MulBy014(&line.C0.B0, &line.C0.B1, &line.C1.B1)
		if !got.Equal(&want) {
			t.Fatal("projective line")
		}
	}
}

func TestPreparedLinesReuse(t *testing.T) {
	_, _, p, q := Generators()
	lines := [][2][len(LoopCounter) - 1]LineEvaluationAff{PrecomputeLines(q)}
	for range 2 {
		want, err := Pair([]G1Affine{p}, []G2Affine{q})
		if err != nil {
			t.Fatal(err)
		}
		got, err := PairFixedQ([]G1Affine{p}, lines)
		if err != nil || !got.Equal(&want) {
			t.Fatal("prepared product differs", err)
		}
		p.Double(&p)
	}
}
