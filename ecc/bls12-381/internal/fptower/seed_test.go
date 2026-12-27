package fptower

import (
	"math/big"
	"testing"
)

func TestSeedPowers(t *testing.T) {
	// Map a deterministic nonzero field element into the cyclotomic subgroup.
	var x, g, h E12
	x.SetOne()
	x.C1.B0.SetOne()
	x.C0.B2.SetOne()
	h.Inverse(&x)
	g.Conjugate(&x).Mul(&g, &h)
	h.FrobeniusSquare(&g)
	g.Mul(&g, &h)
	for _, n := range []uint64{3, 5, 7, 7566188111470821376} {
		var want E12
		want.Exp(g, new(big.Int).SetUint64(n))
		got := g
		switch n {
		case 3:
			got.CyclotomicCube(&got)
		case 5:
			got.cyclotomicPow5(&got)
		case 7:
			got.cyclotomicPow7(&got)
		default:
			want.Conjugate(&want)
			got.ExptHalf(&got)
		}
		if !got.Equal(&want) {
			t.Fatalf("wrong in-place power for %d", n)
		}
	}
	var compressed [3]E12
	compressed[0].CyclotomicSquareCompressed(&g)
	compressed[1].SetOne()
	compressed[2].CyclotomicSquareCompressed(&compressed[0])
	decompressTriple(&compressed)
	h.Square(&g)
	if !compressed[0].Equal(&h) || !compressed[1].IsOne() {
		t.Fatal("mixed identity recovery")
	}
	h.Square(&h)
	if !compressed[2].Equal(&h) {
		t.Fatal("last recovered square")
	}
}
