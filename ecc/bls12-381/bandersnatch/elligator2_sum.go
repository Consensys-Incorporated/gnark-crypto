// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package bandersnatch

import (
	"github.com/consensys/gnark-crypto/ecc/bls12-381/fr"
	"github.com/consensys/gnark-crypto/internal/swiftec"
)

// Bandersnatch has full rational 2-torsion. Add on the Elligator-compatible
// source, then clear the cofactor and apply the degree-eight isogeny once.
func ell2Sum(x0, y0, x1, y1 fr.Element) PointAffine {
	x0.Add(&x0, &ell2Shift)
	x1.Add(&x1, &ell2Shift)
	var num, den fr.Element
	if x0.Equal(&x1) {
		if !y0.Equal(&y1) || y0.IsZero() {
			return PointAffine{Y: fr.One()}
		}
		num.Square(&x0)
		den.Double(&num)
		num.Add(&num, &den).Add(&num, &ell2ShortA)
		den.Double(&y0)
	} else {
		num.Sub(&y1, &y0)
		den.Sub(&x1, &x0)
	}
	var slope, x, y fr.Element
	slope.Div(&num, &den)
	x.Square(&slope).Sub(&x, &x0).Sub(&x, &x1)
	y.Sub(&x0, &x).Mul(&y, &slope).Sub(&y, &y0)
	x, y = swiftec.ClearAndMapEdwards(x, y, &ell2ShortA, &ell2Shift, &ell2TargetK, ell2Duals, ell2Doublings)
	return PointAffine{X: x, Y: y}
}
