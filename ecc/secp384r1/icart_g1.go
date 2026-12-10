// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"crypto/sha512"
	"errors"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
)

const icartSuitePrefix = "gnark-crypto/Icart-v1/secp384r1/G1/"

// HashToG1Icart hashes msg to P-384 G1 with the two-map Icart random-oracle
// construction of Brier et al. (https://eprint.iacr.org/2009/340).
// This experimental, variable-time suite is intended for public inputs.
//
// It hashes to two field elements with SHA-384 XMD and 192 bits of reduction
// slack (72 bytes per element), maps them separately, and adds the points.
// P-384 G1 has cofactor one.
// The suite prefixes the nonempty application dst with
// "gnark-crypto/Icart-v1/secp384r1/G1/" and shortens oversized tags
// according to RFC 9380 §5.3.3.
func HashToG1Icart(msg, dst []byte) (G1Affine, error) {
	if len(dst) == 0 {
		return G1Affine{}, errors.New("empty Icart domain separation tag")
	}
	var tag []byte
	if len(dst) > 255-len(icartSuitePrefix) {
		h := sha512.New384()
		h.Write([]byte("H2C-OVERSIZE-DST-" + icartSuitePrefix))
		h.Write(dst)
		tag = h.Sum(nil)
	} else {
		tag = append([]byte(icartSuitePrefix), dst...)
	}
	u, err := hashToField(msg, tag, 2)
	if err != nil {
		return G1Affine{}, err
	}
	p := icartMap(&u[0])
	q := icartMap(&u[1])
	p.AddAssign(&q)
	var res G1Affine
	res.FromJacobian(&p)
	return res, nil
}

// icartMap evaluates Icart's map with Jacobian Z=6u. This scaling keeps both
// maps and their sum projective until the final conversion to affine.
func icartMap(u *fp.Element) G1Jac {
	if u.IsZero() {
		return g1Infinity
	}

	// In affine coordinates v=(3a-u⁴)/(6u), s=u²/3,
	// x=cbrt(v²-b-s³)+s and y=ux+v. For P-384, a=-3.
	var p G1Jac
	p.Z.Double(u)
	fp.MulBy3(&p.Z)
	var u2, u4, z2, z6, vZ3, sZ2, bZ6, rad fp.Element
	u2.Square(u)
	u4.Square(&u2)
	z2.Square(&p.Z)
	z6.Cube(&z2)
	vZ3.SetInt64(-9).Sub(&vZ3, &u4).Mul(&vZ3, &z2) // vZ³
	sZ2.Double(&u4).Double(&sZ2)
	fp.MulBy3(&sZ2) // sZ² = 12u⁴

	// Every field element has a unique cube root since p ≡ 2 mod 3.
	// Multiplying the radicand by Z⁶ scales its cube root by Z².
	bZ6.Mul(&bCurveCoeff, &z6)
	rad.Cube(&sZ2).Add(&rad, &bZ6)
	var vZ3Squared fp.Element
	vZ3Squared.Square(&vZ3)
	rad.Sub(&vZ3Squared, &rad)
	p.X.Cbrt(&rad).Add(&p.X, &sZ2)
	p.Y.Mul(u, &p.Z).Mul(&p.Y, &p.X).Add(&p.Y, &vZ3)
	return p
}
