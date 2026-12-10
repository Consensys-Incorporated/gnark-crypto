// Copyright 2021 The Go Authors. All rights reserved.
// Adapted from crypto/internal/fips140/nistec/p384.go. See fp/LICENSE.p384.
package secp384r1

import "github.com/consensys/gnark-crypto/ecc/secp384r1/fp"

// Homogeneous projective coordinates (X/Z,Y/Z), with identity (0:1:0).
type p384Point struct{ x, y, z fp.Element }

// Add sets q = p1 + p2, and returns q. The points may overlap.
func (q *p384Point) Add(p1, p2 *p384Point) *p384Point {
	// Complete addition formula for a = -3 from "Complete addition formulas for
	// prime order elliptic curves" (https://eprint.iacr.org/2015/1060), §A.2.

	t0 := new(fp.Element).Mul(&p1.x, &p2.x)     // t0 := X1 * X2
	t1 := new(fp.Element).Mul(&p1.y, &p2.y)     // t1 := Y1 * Y2
	t2 := new(fp.Element).Mul(&p1.z, &p2.z)     // t2 := Z1 * Z2
	t3 := new(fp.Element).Add(&p1.x, &p1.y)     // t3 := X1 + Y1
	t4 := new(fp.Element).Add(&p2.x, &p2.y)     // t4 := X2 + Y2
	t3.Mul(t3, t4)                              // t3 := t3 * t4
	t4.Add(t0, t1)                              // t4 := t0 + t1
	t3.Sub(t3, t4)                              // t3 := t3 - t4
	t4.Add(&p1.y, &p1.z)                        // t4 := Y1 + Z1
	x3 := new(fp.Element).Add(&p2.y, &p2.z)     // X3 := Y2 + Z2
	t4.Mul(t4, x3)                              // t4 := t4 * X3
	x3.Add(t1, t2)                              // X3 := t1 + t2
	t4.Sub(t4, x3)                              // t4 := t4 - X3
	x3.Add(&p1.x, &p1.z)                        // X3 := X1 + Z1
	y3 := new(fp.Element).Add(&p2.x, &p2.z)     // Y3 := X2 + Z2
	x3.Mul(x3, y3)                              // X3 := X3 * Y3
	y3.Add(t0, t2)                              // Y3 := t0 + t2
	y3.Sub(x3, y3)                              // Y3 := X3 - Y3
	z3 := new(fp.Element).Mul(&bCurveCoeff, t2) // Z3 := b * t2
	x3.Sub(y3, z3)                              // X3 := Y3 - Z3
	z3.Add(x3, x3)                              // Z3 := X3 + X3
	x3.Add(x3, z3)                              // X3 := X3 + Z3
	z3.Sub(t1, x3)                              // Z3 := t1 - X3
	x3.Add(t1, x3)                              // X3 := t1 + X3
	y3.Mul(&bCurveCoeff, y3)                    // Y3 := b * Y3
	t1.Add(t2, t2)                              // t1 := t2 + t2
	t2.Add(t1, t2)                              // t2 := t1 + t2
	y3.Sub(y3, t2)                              // Y3 := Y3 - t2
	y3.Sub(y3, t0)                              // Y3 := Y3 - t0
	t1.Add(y3, y3)                              // t1 := Y3 + Y3
	y3.Add(t1, y3)                              // Y3 := t1 + Y3
	t1.Add(t0, t0)                              // t1 := t0 + t0
	t0.Add(t1, t0)                              // t0 := t1 + t0
	t0.Sub(t0, t2)                              // t0 := t0 - t2
	t1.Mul(t4, y3)                              // t1 := t4 * Y3
	t2.Mul(t0, y3)                              // t2 := t0 * Y3
	y3.Mul(x3, z3)                              // Y3 := X3 * Z3
	y3.Add(y3, t2)                              // Y3 := Y3 + t2
	x3.Mul(t3, x3)                              // X3 := t3 * X3
	x3.Sub(x3, t1)                              // X3 := X3 - t1
	z3.Mul(t4, z3)                              // Z3 := t4 * Z3
	t1.Mul(t3, t0)                              // t1 := t3 * t0
	z3.Add(z3, t1)                              // Z3 := Z3 + t1

	q.x.Set(x3)
	q.y.Set(y3)
	q.z.Set(z3)
	return q
}

// Double sets q = p + p, and returns q. The points may overlap.
func (q *p384Point) Double(p *p384Point) *p384Point {
	// Complete addition formula for a = -3 from "Complete addition formulas for
	// prime order elliptic curves" (https://eprint.iacr.org/2015/1060), §A.2.

	t0 := new(fp.Element).Square(&p.x)          // t0 := X ^ 2
	t1 := new(fp.Element).Square(&p.y)          // t1 := Y ^ 2
	t2 := new(fp.Element).Square(&p.z)          // t2 := Z ^ 2
	t3 := new(fp.Element).Mul(&p.x, &p.y)       // t3 := X * Y
	t3.Add(t3, t3)                              // t3 := t3 + t3
	z3 := new(fp.Element).Mul(&p.x, &p.z)       // Z3 := X * Z
	z3.Add(z3, z3)                              // Z3 := Z3 + Z3
	y3 := new(fp.Element).Mul(&bCurveCoeff, t2) // Y3 := b * t2
	y3.Sub(y3, z3)                              // Y3 := Y3 - Z3
	x3 := new(fp.Element).Add(y3, y3)           // X3 := Y3 + Y3
	y3.Add(x3, y3)                              // Y3 := X3 + Y3
	x3.Sub(t1, y3)                              // X3 := t1 - Y3
	y3.Add(t1, y3)                              // Y3 := t1 + Y3
	y3.Mul(x3, y3)                              // Y3 := X3 * Y3
	x3.Mul(x3, t3)                              // X3 := X3 * t3
	t3.Add(t2, t2)                              // t3 := t2 + t2
	t2.Add(t2, t3)                              // t2 := t2 + t3
	z3.Mul(&bCurveCoeff, z3)                    // Z3 := b * Z3
	z3.Sub(z3, t2)                              // Z3 := Z3 - t2
	z3.Sub(z3, t0)                              // Z3 := Z3 - t0
	t3.Add(z3, z3)                              // t3 := Z3 + Z3
	z3.Add(z3, t3)                              // Z3 := Z3 + t3
	t3.Add(t0, t0)                              // t3 := t0 + t0
	t0.Add(t3, t0)                              // t0 := t3 + t0
	t0.Sub(t0, t2)                              // t0 := t0 - t2
	t0.Mul(t0, z3)                              // t0 := t0 * Z3
	y3.Add(y3, t0)                              // Y3 := Y3 + t0
	t0.Mul(&p.y, &p.z)                          // t0 := Y * Z
	t0.Add(t0, t0)                              // t0 := t0 + t0
	z3.Mul(t0, z3)                              // Z3 := t0 * Z3
	x3.Sub(x3, z3)                              // X3 := X3 - Z3
	z3.Mul(t0, t1)                              // Z3 := t0 * t1
	z3.Add(z3, z3)                              // Z3 := Z3 + Z3
	z3.Add(z3, z3)                              // Z3 := Z3 + Z3

	q.x.Set(x3)
	q.y.Set(y3)
	q.z.Set(z3)
	return q
}
