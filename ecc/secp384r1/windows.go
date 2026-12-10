// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"crypto/subtle"
	"math/big"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
	"github.com/consensys/gnark-crypto/ecc/secp384r1/fr"
)

const generatorWidth = 6
const variableWidth = 5

// fixedTableRows exposes slices into the static table; the points are never copied.
var fixedTableRows = func() (rows [len(p384GeneratorTable)][]G1Affine) {
	for i := range rows {
		rows[i] = p384GeneratorTable[i][:]
	}
	return
}()

func scalarBytes(s *big.Int) (buf [fr.Bytes]byte) {
	if s.Sign() < 0 || s.BitLen() > 384 {
		var k big.Int
		k.Mod(s, fr.Modulus()).FillBytes(buf[:])
	} else {
		s.FillBytes(buf[:])
	}
	return
}

// signedDigits recodes the 384-bit integer in balanced radix 2^width.
// Ties use the positive representative, so the top partial window fits.
func signedDigits(k *[48]byte, width uint) (digits [97]int8) {
	carry := 0
	for i := 0; i <= 384/int(width); i++ {
		value := carry
		for j := uint(0); j < width; j++ {
			bit := uint(i)*width + j
			if bit < 384 {
				value += int((k[47-bit/8]>>(bit%8))&1) << j
			}
		}
		carry = (value + (1 << (width - 1)) - 1) >> width
		digits[i] = int8(value - (carry << width))
	}
	return
}

func digitParts(d int8) (abs int32, negative int) {
	x := int32(d)
	sign := x >> 31
	return (x ^ sign) - sign, int(-sign)
}

func selectAffine(row []G1Affine, d int8) p384Point {
	abs, negative := digitParts(d)
	var p p384Point
	for i := range row {
		pick := subtle.ConstantTimeEq(abs, int32(i+1))
		p.x.Select(pick, &p.x, &row[i].X)
		p.y.Select(pick, &p.y, &row[i].Y)
	}
	var neg, one fp.Element
	neg.Neg(&p.y)
	p.y.Select(negative, &p.y, &neg)
	one.SetOne()
	zero := subtle.ConstantTimeEq(abs, 0)
	p.y.Select(zero, &p.y, &one)
	p.z.Select(1-zero, &p.z, &one)
	return p
}

func fixedWindow(k *[48]byte, table [][]G1Affine, width uint) p384Point {
	digits := signedDigits(k, width)
	var acc p384Point
	acc.y.SetOne()
	for i, row := range table {
		q := selectAffine(row, digits[i])
		acc.Add(&acc, &q)
	}
	return acc
}

func variableWindow(base *G1Affine, k *[48]byte, width uint) p384Point {
	var table [16]p384Point
	one := fp.One()
	infinity := subtle.ConstantTimeEq(int32(nonzero(&base.X)|nonzero(&base.Y)), 0)
	table[0].x = base.X
	table[0].y.Select(infinity, &base.Y, &one)
	table[0].z.Select(1-infinity, &table[0].z, &one)
	size := 1 << (width - 1)
	for i := 1; i < size; i++ {
		if i%2 == 1 {
			table[i].Double(&table[i/2])
		} else {
			table[i].Add(&table[i-1], &table[0])
		}
	}
	digits := signedDigits(k, width)
	var acc p384Point
	acc.y = one
	for i := 384 / int(width); i >= 0; i-- {
		if i != 384/int(width) {
			for range width {
				acc.Double(&acc)
			}
		}
		abs, negative := digitParts(digits[i])
		var q p384Point
		q.y = one
		for j := 0; j < size; j++ {
			pick := subtle.ConstantTimeEq(abs, int32(j+1))
			v := &table[j]
			q.x.Select(pick, &q.x, &v.x)
			q.y.Select(pick, &q.y, &v.y)
			q.z.Select(pick, &q.z, &v.z)
		}
		var neg fp.Element
		neg.Neg(&q.y)
		q.y.Select(negative, &q.y, &neg)
		acc.Add(&acc, &q)
	}
	return acc
}

func nonzero(x *fp.Element) int {
	v := x[0] | x[1] | x[2] | x[3] | x[4] | x[5]
	return int((v | -v) >> 63)
}

func (p *p384Point) affine(out *G1Affine) *G1Affine {
	var inv fp.Element
	// p-2 = 4*((p-3)/4)+1; zero maps to the affine identity.
	inv.ExpBySqrtPm3o4(p.z).Square(&inv).Square(&inv).Mul(&inv, &p.z)
	out.X.Mul(&p.x, &inv)
	out.Y.Mul(&p.y, &inv)
	return out
}

func (p *p384Point) jacobian(out *G1Jac) *G1Jac {
	out.X.Mul(&p.x, &p.z)
	out.Y.Square(&p.z).Mul(&out.Y, &p.y)
	out.Z = p.z
	one := fp.One()
	z := 1 - nonzero(&p.z)
	out.X.Select(z, &out.X, &one)
	out.Y.Select(z, &out.Y, &one)
	return out
}

// ScalarMultiplicationBaseBytes multiplies the generator by a fixed-width big-endian scalar.
func (p *G1Affine) ScalarMultiplicationBaseBytes(k *[48]byte) *G1Affine {
	q := fixedWindow(k, fixedTableRows[:], generatorWidth)
	return q.affine(p)
}

// ScalarMultiplicationBytes multiplies an on-curve point by a fixed-width big-endian scalar.
func (p *G1Affine) ScalarMultiplicationBytes(base *G1Affine, k *[48]byte) *G1Affine {
	q := variableWindow(base, k, variableWidth)
	return q.affine(p)
}
