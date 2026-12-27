// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fptower

import "github.com/consensys/gnark-crypto/ecc/bw6-761/fp"

// Since v^6 = -4, i = v^3/2 satisfies i² = -1.
// Group the coefficients as a0 + a1*v + a2*v² over Fp[i].
type toomValue struct{ re, im fp.Element }

// toomEvaluations holds the values at 0, 1, -1, i and infinity, respectively.
type toomEvaluations [5]toomValue

func (e *toomEvaluations) set(x *E6) {
	a0, a2 := &e[0], &e[4]
	var a1, sum, diff toomValue
	a0.re, a1.re, a2.re = x.B0.A0, x.B1.A0, x.B0.A1
	a0.im.Double(&x.B1.A1)
	a1.im.Double(&x.B0.A2)
	a2.im.Double(&x.B1.A2)

	sum.re.Add(&a0.re, &a2.re)
	sum.im.Add(&a0.im, &a2.im)
	e[1].re.Add(&sum.re, &a1.re)
	e[1].im.Add(&sum.im, &a1.im)
	e[2].re.Sub(&sum.re, &a1.re)
	e[2].im.Sub(&sum.im, &a1.im)
	diff.re.Sub(&a0.re, &a2.re)
	diff.im.Sub(&a0.im, &a2.im)
	e[3].re.Sub(&diff.re, &a1.im)
	e[3].im.Add(&diff.im, &a1.re)
}

func (z *E6) mulToom(x, y *E6) *E6 {
	var a, b toomEvaluations
	a.set(x)
	b.set(y)
	for j := range a {
		u, v := &a[j], &b[j]
		var s, t, re, im fp.Element
		s.Add(&u.re, &u.im)
		t.Add(&v.re, &v.im)
		s.Mul(&s, &t)
		re.Mul(&u.re, &v.re)
		im.Mul(&u.im, &v.im)
		u.re.Sub(&re, &im)
		u.im.Sub(&s, &re).Sub(&u.im, &im)
	}
	return z.interpolateToom(&a)
}

// Interpolate as in ePrint 2026/2667, §6.1, then fold v³ = 2i
// and convert the three imaginary components back to the tower basis.
func (z *E6) interpolateToom(e *toomEvaluations) *E6 {
	zero, plus, minus, atI, infinity := &e[0], &e[1], &e[2], &e[3], &e[4]
	var odd, ends, c2, delta, c3 toomValue
	// odd = c1+c3, and atI = ends-c2+i*(c1-c3).
	odd.re.Sub(&plus.re, &minus.re)
	odd.im.Sub(&plus.im, &minus.im)
	odd.re.Halve()
	odd.im.Halve()
	ends.re.Add(&zero.re, &infinity.re)
	ends.im.Add(&zero.im, &infinity.im)
	c2.re.Sub(&plus.re, &odd.re).Sub(&c2.re, &ends.re)
	c2.im.Sub(&plus.im, &odd.im).Sub(&c2.im, &ends.im)
	delta.re.Sub(&atI.re, &ends.re).Add(&delta.re, &c2.re)
	delta.im.Sub(&atI.im, &ends.im).Add(&delta.im, &c2.im)
	c3.re.Sub(&odd.re, &delta.im)
	c3.im.Add(&odd.im, &delta.re)
	// c3 currently holds twice the coefficient. Use that scale to fold v³.
	z.B0.A0.Sub(&zero.re, &c3.im)
	z.B1.A1.Add(&zero.im, &c3.re)
	z.B1.A1.Halve()
	c3.re.Halve()
	c3.im.Halve()
	var t fp.Element
	t.Double(&infinity.im)
	z.B1.A0.Sub(&odd.re, &c3.re).Sub(&z.B1.A0, &t)
	z.B0.A2.Sub(&odd.im, &c3.im)
	z.B0.A2.Halve()
	z.B0.A2.Add(&z.B0.A2, &infinity.re)
	z.B0.A1 = c2.re
	z.B1.A2 = c2.im
	z.B1.A2.Halve()
	return z
}
