package fptower

import (
	"github.com/consensys/gnark-crypto/ecc/bn254/fp"
	"math/big"
	"testing"
)

func TestNonResidueBoundaries(t *testing.T) {
	// Exercise both ends of every high-byte interval, including carries
	// into limb five. Raw limbs are valid Montgomery residues below p.
	p := fp.Modulus()
	limit := new(big.Int).Mul(p, big.NewInt(10))
	var xi E2
	xi.A0.SetUint64(9)
	xi.A1.SetOne()
	for i := int64(0); ; i++ {
		start := new(big.Int).Lsh(big.NewInt(i), 248)
		if start.Cmp(limit) >= 0 {
			break
		}
		end := new(big.Int).Lsh(big.NewInt(i+1), 248)
		if end.Cmp(limit) > 0 {
			end.Set(limit)
		}
		end.Sub(end, big.NewInt(1))
		for _, v := range []*big.Int{start, end} {
			var a E2
			var q, r big.Int
			q.QuoRem(v, big.NewInt(9), &r)
			if q.Cmp(p) >= 0 {
				q.Sub(p, big.NewInt(1))
				r.Mul(&q, big.NewInt(9))
				r.Sub(v, &r)
			}
			for j := range a.A0 {
				a.A0[j] = r.Uint64()
				a.A1[j] = q.Uint64()
				q.Rsh(&q, 64)
				r.Rsh(&r, 64)
			}
			var want E2
			want.Mul(&a, &xi)
			a.MulByNonResidue(&a)
			if !a.Equal(&want) {
				t.Fatalf("incorrect product at %s", v)
			}
		}
	}
}
