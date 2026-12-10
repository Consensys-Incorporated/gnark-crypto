// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp256r1

import (
	"encoding/binary"
	"math/big"
	"math/bits"

	"github.com/consensys/gnark-crypto/ecc/secp256r1/fp"
	"github.com/consensys/gnark-crypto/ecc/secp256r1/fr"
)

type p256GeneratorRow [32]G1Affine

// p256Projective represents (X/Z, Y/Z) and admits complete mixed addition.
type p256Projective struct{ x, y, z fp.Element }

func p256MulGenerator(s *big.Int) p256Projective {
	if s.Sign() < 0 || s.BitLen() > 256 {
		s = new(big.Int).Mod(s, fr.Modulus())
	}
	var buf [32]byte
	s.FillBytes(buf[:])

	// Adding the odd group order to an even scalar gives an equivalent odd
	// integer k. Keep the 257th bit, including when s is zero.
	var k [5]uint64
	mask := uint64(buf[31]&1) - 1
	var carry uint64
	for i, n := range p256Order {
		k[i], carry = bits.Add64(binary.BigEndian.Uint64(buf[24-8*i:]), n&mask, carry)
	}
	k[4] = carry

	// Write t = (k-1)/2 in radix 64. The low 42 digits d contribute
	// (2d-63)*64^i and the top digit contributes (2d+1)*64^42.
	// Their sum telescopes to 2t+1 = k. Every digit is odd and nonzero.
	var q G1Affine
	selectSigned := func(i int) {
		bit := uint(i*6 + 1)
		word, shift := bit/64, bit%64
		d := ((k[word] >> shift) | (k[word+1] << (64 - shift))) & 63
		negative := 1 ^ (d >> 5)
		index := (d ^ -negative) & 31
		p256SelectGenerator(&q, &p256GeneratorTable[i], int(index))
		var neg fp.Element
		neg.Sub(&neg, &q.Y)
		q.Y.Select(int(negative), &q.Y, &neg)
	}
	selectSigned(0)
	p := p256Projective{x: q.X, y: q.Y, z: fp.One()}
	for i := 1; i < 42; i++ {
		selectSigned(i)
		// The partial scalar is odd and has magnitude < 64^i. The new
		// term has magnitude >= 64^i and their magnitudes sum to less
		// than 64^(i+1) <= 2^252 < n. They cannot be equal or opposites.
		p.addDistinct(&q)
	}
	top := (k[3] >> 61) | (k[4] << 3)
	p256SelectGenerator(&q, &p256GeneratorTable[42], int(top))
	// The top term can wrap around n. Use the complete formula here.
	p.addAffine(&q)
	return p
}

// addDistinct adds a finite affine point with a different affine x coordinate
// to a finite projective point (EFD, short Weierstrass, madd-1998-cmo).
func (p *p256Projective) addDistinct(q *G1Affine) {
	var u, v, vv, vvv, r, a, t fp.Element
	u.Mul(&q.Y, &p.z).Sub(&u, &p.y)
	v.Mul(&q.X, &p.z).Sub(&v, &p.x)
	vv.Square(&v)
	vvv.Mul(&vv, &v)
	r.Mul(&vv, &p.x)
	a.Square(&u).Mul(&a, &p.z).Sub(&a, &vvv)
	t.Double(&r)
	a.Sub(&a, &t)
	t.Mul(&vvv, &p.y)
	p.y.Sub(&r, &a).Mul(&p.y, &u).Sub(&p.y, &t)
	p.x.Mul(&v, &a)
	p.z.Mul(&p.z, &vvv)
}

// addAffine uses the complete mixed formula for a = -3 from Renes, Costello
// and Batina, Algorithm 5 (https://eprint.iacr.org/2015/1060).
func (p *p256Projective) addAffine(q *G1Affine) {
	var xx, yy, xy, yz, xz, bz, t, u fp.Element
	xx.Mul(&p.x, &q.X)
	yy.Mul(&p.y, &q.Y)
	xy.Add(&q.X, &q.Y)
	t.Add(&p.x, &p.y)
	xy.Mul(&xy, &t)
	t.Add(&xx, &yy)
	xy.Sub(&xy, &t)
	yz.Mul(&q.Y, &p.z).Add(&yz, &p.y)
	xz.Mul(&q.X, &p.z).Add(&xz, &p.x)
	bz.Mul(&bCurveCoeff, &p.z)

	var x, y, z fp.Element
	x.Sub(&xz, &bz)
	fp.MulBy3(&x)
	z.Sub(&yy, &x)
	x.Add(&yy, &x)
	y.Mul(&bCurveCoeff, &xz)
	t.Double(&p.z).Add(&t, &p.z)
	y.Sub(&y, &t).Sub(&y, &xx)
	fp.MulBy3(&y)
	fp.MulBy3(&xx)
	xx.Sub(&xx, &t)

	t.Mul(&yz, &y)
	u.Mul(&xx, &y)
	p.y.Mul(&x, &z).Add(&p.y, &u)
	p.x.Mul(&xy, &x).Sub(&p.x, &t)
	t.Mul(&xy, &xx)
	p.z.Mul(&yz, &z).Add(&p.z, &t)
}

func (p *G1Affine) fromP256Projective(q *p256Projective) *G1Affine {
	var inv fp.Element
	inv.Inverse(&q.z) // Inverse(0) is zero, yielding affine infinity (0, 0).
	p.X.Mul(&q.x, &inv)
	p.Y.Mul(&q.y, &inv)
	return p
}

func (p *G1Jac) fromP256Projective(q *p256Projective) *G1Jac {
	if q.z.IsZero() {
		return p.Set(&g1Infinity)
	}
	p.X.Mul(&q.x, &q.z)
	p.Y.Square(&q.z).Mul(&p.Y, &q.y)
	p.Z = q.z
	return p
}
