// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fr"
)

func TestScalarMultiplicationAliasing(t *testing.T) {
	n := fr.Modulus()
	cases := []*big.Int{big.NewInt(0), big.NewInt(-1), n, new(big.Int).Neg(n), new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 800), n)}
	for _, s := range cases {
		original := new(big.Int).Set(s)
		for _, factor := range []int64{0, 13} {
			p := referencePoint(t, big.NewInt(factor))
			want := referencePoint(t, new(big.Int).Mul(s, big.NewInt(factor)))
			var j G1Jac
			j.FromAffine(&p)
			p.ScalarMultiplication(&p, s)
			j.ScalarMultiplication(&j, s)
			var affine G1Affine
			if p != want || *affine.FromJacobian(&j) != want || s.Cmp(original) != 0 {
				t.Fatalf("scalar %x, point [%d]G", s, factor)
			}
			if want.IsInfinity() && j != g1Infinity {
				t.Fatal("noncanonical Jacobian identity")
			}
		}
	}
}
