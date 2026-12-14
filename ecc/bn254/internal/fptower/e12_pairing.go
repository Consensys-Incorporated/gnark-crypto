package fptower

func (z *E12) nSquare(n int) {
	for range n {
		z.CyclotomicSquare(z)
	}
}

func (z *E12) nSquareCompressed(n int) {
	for range n {
		z.CyclotomicSquareCompressed(z)
	}
}

// Expt set z to xᵗ (mod q¹²) and return z (t is the generator of the curve)
// t = 4965661367192848881 = 0x44e992b44a6909f1
func (z *E12) Expt(x *E12) *E12 {
	// Expt computation is derived from the addition-subtraction chain
	// (subtraction is a multiplication by the conjugate in the cyclotomic
	// subgroup):
	//
	//	_10      = 2*1
	//	_11      = 1 + _10
	//	_101     = _10 + _11
	//	_111     = _10 + _101
	//	_1000    = 1 + _111
	//	_1000000 = _1000 << 3
	//	_1000101 = _101 + _1000000
	//	i25      = ((_1000101 << 5 - _11) << 4 + _11) << 5
	//	i36      = ((_101 + i25) << 4 - _101) << 4 - _11
	//	i52      = ((i36 << 4 + 1) << 5 + _101) << 5
	//	i66      = ((_111 + i52) << 4 - _111) << 7 + _101
	//	return     (i66 << 5 - 1) << 4 + 1
	//
	// Operations: 60 squares, 17 multiplies, 5 conjugates.

	var result, t0, x3, x5, x7 E12

	// Dictionary: x^3, x^5, x^7, then x^69 in result.
	t0.CyclotomicSquare(x)
	x3.Mul(x, &t0)
	x5.Mul(&t0, &x3)
	x7.Mul(&t0, &x5)
	result.Mul(x, &x7) // x^8
	result.nSquare(3)  // x^64
	result.Mul(&x5, &result)

	// i25 = ((x^69 << 5 - x^3) << 4 + x^3) << 5
	result.nSquare(5)
	t0.Conjugate(&x3)
	result.Mul(&result, &t0)
	result.nSquare(4)
	result.Mul(&result, &x3)
	result.nSquare(5)

	// i36 = ((x^5 * i25) << 4 - x^5) << 4 - x^3
	result.Mul(&result, &x5)
	result.nSquare(4)
	t0.Conjugate(&x5)
	result.Mul(&result, &t0)
	result.nSquare(4)
	t0.Conjugate(&x3)
	result.Mul(&result, &t0)

	// i52 = ((i36 << 4 * x) << 5 * x^5) << 5
	result.nSquare(4)
	result.Mul(&result, x)
	result.nSquare(5)
	result.Mul(&result, &x5)
	result.nSquare(5)

	// i66 = ((x^7 * i52) << 4 - x^7) << 7 * x^5
	result.Mul(&result, &x7)
	result.nSquare(4)
	t0.Conjugate(&x7)
	result.Mul(&result, &t0)
	result.nSquare(7)
	result.Mul(&result, &x5)

	// return (i66 << 5 - x) << 4 * x
	result.nSquare(5)
	t0.Conjugate(x)
	result.Mul(&result, &t0)
	result.nSquare(4)
	z.Mul(&result, x)

	return z
}

// MulBy034 multiplication by sparse element (c0,0,0,c3,c4,0)
func (z *E12) MulBy034(c0, c3, c4 *E2) *E12 {
	var a, b E6
	var h0, h1, hp, hm E2
	a.MulByE2(&z.C0, c0)
	b = z.C1
	h0.Set(c3).Halve()
	h1.Set(c4).Halve()
	hp.Add(&h0, &h1)
	hm.Sub(&h0, &h1)
	b.mulBy01Half(&h0, &h1, &hp, &hm)
	h0.Add(c0, c3).Halve()
	hp.Add(&h0, &h1)
	hm.Sub(&h0, &h1)
	z.C1.Add(&z.C0, &z.C1)
	z.C1.mulBy01Half(&h0, &h1, &hp, &hm)
	z.C1.Sub(&z.C1, &a).Sub(&z.C1, &b)
	z.C0.MulByNonResidue(&b).Add(&z.C0, &a)
	return z
}

// MulBy34 multiplication by sparse element (1,0,0,c3,c4,0)
func (z *E12) MulBy34(c3, c4 *E2) *E12 {
	// (A+Bw)(1+Cw) = A+vBC + (B+AC)w.
	a, b := z.C0, z.C1
	a.MulBy01(c3, c4)
	b.MulBy01(c3, c4).MulByNonResidue(&b)
	z.C0.Add(&z.C0, &b)
	z.C1.Add(&z.C1, &a)
	return z
}

// Mul034By034 multiplication of sparse element (c0,0,0,c3,c4,0) by sparse element (d0,0,0,d3,d4,0)
func Mul034By034(d0, d3, d4, c0, c3, c4 *E2) [5]E2 {
	var z00, tmp, x0, x3, x4, x04, x03, x34 E2
	x0.Mul(c0, d0)
	x3.Mul(c3, d3)
	x4.Mul(c4, d4)
	tmp.Add(c0, c4)
	x04.Add(d0, d4).
		Mul(&x04, &tmp).
		Sub(&x04, &x0).
		Sub(&x04, &x4)
	tmp.Add(c0, c3)
	x03.Add(d0, d3).
		Mul(&x03, &tmp).
		Sub(&x03, &x0).
		Sub(&x03, &x3)
	tmp.Add(c3, c4)
	x34.Add(d3, d4).
		Mul(&x34, &tmp).
		Sub(&x34, &x3).
		Sub(&x34, &x4)

	z00.MulByNonResidue(&x4).
		Add(&z00, &x0)

	return [5]E2{z00, x3, x34, x03, x04}
}

// Mul34By34 multiplication of sparse element (1,0,0,c3,c4,0) by sparse element (1,0,0,d3,d4,0)
func Mul34By34(d3, d4, c3, c4 *E2) [5]E2 {
	var z00, tmp, x0, x3, x4, x04, x03, x34 E2
	x3.Mul(c3, d3)
	x4.Mul(c4, d4)
	x04.Add(c4, d4)
	x03.Add(c3, d3)
	tmp.Add(c3, c4)
	x34.Add(d3, d4).
		Mul(&x34, &tmp).
		Sub(&x34, &x3).
		Sub(&x34, &x4)

	x0.SetOne()
	z00.MulByNonResidue(&x4).
		Add(&z00, &x0)

	return [5]E2{z00, x3, x34, x03, x04}
}

// MulBy01234 multiplies z by an E12 sparse element of the form (x0, x1, x2, x3, x4, 0)
func (z *E12) MulBy01234(x *[5]E2) *E12 {
	var c1, a, b, c, z0, z1 E6
	c0 := &E6{B0: x[0], B1: x[1], B2: x[2]}
	c1.B0 = x[3]
	c1.B1 = x[4]
	a.Add(&z.C0, &z.C1)
	b.Add(c0, &c1)
	a.Mul(&a, &b)
	b.Mul(&z.C0, c0)
	c.Set(&z.C1).MulBy01(&x[3], &x[4])
	z1.Sub(&a, &b)
	z1.Sub(&z1, &c)
	z0.MulByNonResidue(&c)
	z0.Add(&z0, &b)

	z.C0 = z0
	z.C1 = z1

	return z
}

// mulBy01Half multiplies by 2(h0+h1*v) using evaluations at 0, ∞, 1 and -1.
func (x *E6) mulBy01Half(h0, h1, hp, hm *E2) {
	var p0, pi, plus, minus, sum E2
	sum.Add(&x.B0, &x.B2)
	plus.Add(&sum, &x.B1).Mul(&plus, hp)
	minus.Sub(&sum, &x.B1).Mul(&minus, hm)
	p0.Mul(&x.B0, h0).Double(&p0)
	pi.Mul(&x.B2, h1).Double(&pi)
	x.B0.MulByNonResidue(&pi).Add(&x.B0, &p0)
	x.B1.Sub(&plus, &minus).Sub(&x.B1, &pi)
	x.B2.Add(&plus, &minus).Sub(&x.B2, &p0)
}

// MulBy34Half multiplies by (1,0,0,2h0,2h1,0).
func (z *E12) MulBy34Half(h0, h1 *E2) *E12 {
	var hp, hm E2
	hp.Add(h0, h1)
	hm.Sub(h0, h1)
	a, b := z.C0, z.C1
	a.mulBy01Half(h0, h1, &hp, &hm)
	b.mulBy01Half(h0, h1, &hp, &hm)
	b.MulByNonResidue(&b)
	z.C0.Add(&z.C0, &b)
	z.C1.Add(&z.C1, &a)
	return z
}

// SquareLine shares the square's cross product with the first pre-halved line.
func (z *E12) SquareLine(h0, h1 *E2) {
	var a, b, t, ab E6
	a.Sub(&z.C0, &z.C1)
	t.MulByNonResidue(&z.C1)
	b.Sub(&z.C0, &t)
	ab.Mul(&z.C0, &z.C1)
	a.Mul(&a, &b).Add(&a, &ab)
	t.MulByNonResidue(&ab)
	a.Add(&a, &t)
	var hp, hm E2
	hp.Add(h0, h1)
	hm.Sub(h0, h1)
	z.C0 = a
	z.C1.Double(&ab)
	a.mulBy01Half(h0, h1, &hp, &hm)
	t.mulBy01Half(h0, h1, &hp, &hm)
	t.Double(&t)
	z.C0.Add(&z.C0, &t)
	z.C1.Add(&z.C1, &a)
}
