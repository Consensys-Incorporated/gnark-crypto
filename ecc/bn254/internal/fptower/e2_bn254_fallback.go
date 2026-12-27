//go:build !amd64

// Copyright 2020-2025 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fptower

import "math/bits"
import "github.com/consensys/gnark-crypto/ecc/bn254/fp"

// MulByNonResidue multiplies a E2 by (9,1)
func (z *E2) MulByNonResidue(x *E2) *E2 {
	var y, a fp.Element
	var borrow uint64
	y[0], borrow = bits.Sub64(nrQ0, x.A1[0], 0)
	y[1], borrow = bits.Sub64(nrQ1, x.A1[1], borrow)
	y[2], borrow = bits.Sub64(nrQ2, x.A1[2], borrow)
	y[3], _ = bits.Sub64(nrQ3, x.A1[3], borrow)
	mul9Add(&a, &x.A0, &y)
	mul9Add(&z.A1, &x.A1, &x.A0)
	z.A0 = a
	return z
}

const (
	nrQ0 uint64 = 4332616871279656263
	nrQ1 uint64 = 10917124144477883021
	nrQ2 uint64 = 13281191951274694749
	nrQ3 uint64 = 3486998266802970665
)

// mul9Add computes 9*x+y for x<q and y<=q. Work in five limbs until
// subtracting k*q. Using limb products avoids a data-dependent lookup.
func mul9Add(z, x, y *fp.Element) {
	var t [5]uint64
	var c uint64
	t[0], c = bits.Add64(x[0]<<3, x[0], 0)
	t[1], c = bits.Add64(x[1]<<3|x[0]>>61, x[1], c)
	t[2], c = bits.Add64(x[2]<<3|x[1]>>61, x[2], c)
	t[3], c = bits.Add64(x[3]<<3|x[2]>>61, x[3], c)
	t[4] = x[3]>>61 + c
	t[0], c = bits.Add64(t[0], y[0], 0)
	t[1], c = bits.Add64(t[1], y[1], c)
	t[2], c = bits.Add64(t[2], y[2], c)
	t[3], c = bits.Add64(t[3], y[3], c)
	t[4] += c
	// For top=floor(t/2^248), k=floor(1354*top/2^16) is at most
	// floor(t/q) and at most one below it for 0<=t<10q.
	k := (t[4]<<8 | t[3]>>56) * 1354 >> 16
	var m fp.Element
	hi0, lo0 := bits.Mul64(nrQ0, k)
	hi1, lo1 := bits.Mul64(nrQ1, k)
	hi2, lo2 := bits.Mul64(nrQ2, k)
	_, lo3 := bits.Mul64(nrQ3, k)
	m[0] = lo0
	m[1], c = bits.Add64(lo1, hi0, 0)
	m[2], c = bits.Add64(lo2, hi1, c)
	m[3], _ = bits.Add64(lo3, hi2, c)
	var r fp.Element
	r[0], c = bits.Sub64(t[0], m[0], 0)
	r[1], c = bits.Sub64(t[1], m[1], c)
	r[2], c = bits.Sub64(t[2], m[2], c)
	r[3], _ = bits.Sub64(t[3], m[3], c)
	// The remainder is below 2q, so one conditional subtraction suffices.
	m[0], c = bits.Sub64(r[0], nrQ0, 0)
	m[1], c = bits.Sub64(r[1], nrQ1, c)
	m[2], c = bits.Sub64(r[2], nrQ2, c)
	m[3], c = bits.Sub64(r[3], nrQ3, c)
	mask := -c
	z[0] = m[0] ^ ((r[0] ^ m[0]) & mask)
	z[1] = m[1] ^ ((r[1] ^ m[1]) & mask)
	z[2] = m[2] ^ ((r[2] ^ m[2]) & mask)
	z[3] = m[3] ^ ((r[3] ^ m[3]) & mask)
}

// Mul sets z to the E2-product of x,y, returns z
func (z *E2) Mul(x, y *E2) *E2 {
	mulGenericE2(z, x, y)
	return z
}

// Square sets z to the E2-product of x,x returns z
func (z *E2) Square(x *E2) *E2 {
	squareGenericE2(z, x)
	return z
}
