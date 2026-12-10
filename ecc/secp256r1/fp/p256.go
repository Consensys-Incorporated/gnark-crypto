// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fp

import "math/bits"

// Add sets z to x + y modulo the P-256 prime and returns z.
func (z *Element) Add(x, y *Element) *Element {
	s0, carry := bits.Add64(x[0], y[0], 0)
	s1, carry := bits.Add64(x[1], y[1], carry)
	s2, carry := bits.Add64(x[2], y[2], carry)
	s3, carry := bits.Add64(x[3], y[3], carry)

	// Subtract p from the five-word sum. Keep the sum if it is below p.
	d0, borrow := bits.Sub64(s0, q0, 0)
	d1, borrow := bits.Sub64(s1, q1, borrow)
	d2, borrow := bits.Sub64(s2, q2, borrow)
	d3, borrow := bits.Sub64(s3, q3, borrow)
	// The top word of the five-word difference is either all ones or zero.
	mask, _ := bits.Sub64(carry, 0, borrow)
	return z.addMaskedModulus(d0, d1, d2, d3, mask)
}

// Double sets z to 2x modulo the P-256 prime and returns z.
func (z *Element) Double(x *Element) *Element {
	return z.Add(x, x)
}

// Sub sets z to x - y modulo the P-256 prime and returns z.
func (z *Element) Sub(x, y *Element) *Element {
	d0, borrow := bits.Sub64(x[0], y[0], 0)
	d1, borrow := bits.Sub64(x[1], y[1], borrow)
	d2, borrow := bits.Sub64(x[2], y[2], borrow)
	d3, borrow := bits.Sub64(x[3], y[3], borrow)

	return z.addMaskedModulus(d0, d1, d2, d3, -borrow)
}

// addMaskedModulus adds p back to the four words when mask is all ones.
// The low word of p is all ones and its third word is zero.
func (z *Element) addMaskedModulus(d0, d1, d2, d3, mask uint64) *Element {
	var carry uint64
	z[0], carry = bits.Add64(d0, mask, 0)
	z[1], carry = bits.Add64(d1, q1&mask, carry)
	z[2], carry = bits.Add64(d2, 0, carry)
	z[3], _ = bits.Add64(d3, q3&mask, carry)
	return z
}

// Mul sets z to x * y modulo the P-256 prime and returns z.
func (z *Element) Mul(x, y *Element) *Element {
	p256Mul(z, x, y)
	return z
}

// Square sets z to x² modulo the P-256 prime and returns z.
func (z *Element) Square(x *Element) *Element {
	p256Square(z, x)
	return z
}
