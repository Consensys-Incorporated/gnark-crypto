package bls12377

import "testing"

func TestAffineProductAndLineReuse(t *testing.T) {
	_, _, p, q := Generators()
	var ps [12]G1Affine
	var qs [12]G2Affine
	for i := range ps {
		ps[i] = p
		qs[i] = q
		p.Double(&p)
		q.Double(&q)
	}
	check := func(n int) {
		t.Helper()
		raw, err := MillerLoop(ps[:n], qs[:n])
		if err != nil {
			t.Fatal(err)
		}
		want := FinalExponentiation(&raw)
		got, err := Pair(ps[:n], qs[:n])
		if err != nil || !got.Equal(&want) {
			t.Fatalf("projective mismatch at %d pairs: %v", n, err)
		}
	}
	check(4)
	check(5)
	check(len(ps))
	lines := [][2][len(LoopCounter) - 1]LineEvaluationAff{PrecomputeLines(qs[0]), PrecomputeLines(qs[1])}
	for i := range 2 {
		got, err := PairFixedQ(ps[i:i+2], lines)
		if err != nil {
			t.Fatal(err)
		}
		want, err := Pair(ps[i:i+2], qs[:2])
		if err != nil || !got.Equal(&want) {
			t.Fatal("prepared lines not reusable", err)
		}
	}
	ps[1].Neg(&ps[0])
	qs[1] = qs[0]
	check(len(ps))
	ps[2] = G1Affine{}
	check(len(ps))
	ps[2] = p
	qs[3] = G2Affine{}
	check(len(ps))
	if _, err := Pair(ps[:], qs[1:]); err == nil {
		t.Fatal("accepted mismatched lengths")
	}
}
