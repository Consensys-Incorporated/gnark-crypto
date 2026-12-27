package fptower

func (z *E24) nSquareCompressed(n int) {
	for range n {
		z.CyclotomicSquareCompressed(z)
	}
}

// Expt set z to x^t in E24 and return z (t is the seed of the curve)
// t = -3218079743 = -2**32+2**30+2**22-2**20+1
//
// Expanded signed form t = -3*2^30 + 3*2^20 + 1: a single compressed run on
// x^3 with snapshots at 20 and 30, decompressed in one batch so both runs
// share a single inversion. On this curve compressed squares pay for a
// decompression after about 5 squares, so the runs stay compressed.
// Operations: 1 cube, 30 compressed squares, 1 batch decompression,
// 2 multiplications, 1 conjugate.
func (z *E24) Expt(x *E24) *E24 {
	var r E24
	r.ExptMinusOne(x)
	return z.Mul(&r, x)
}

// ExptMinusOne raises x to t-1 = 3(2^20 - 2^30) in the cyclotomic subgroup.
func (z *E24) ExptMinusOne(x *E24) *E24 {
	var c, s20, r E24

	c.CyclotomicCube(x)
	c.nSquareCompressed(20)
	s20.Set(&c)
	c.nSquareCompressed(10)
	batch := [2]E24{s20, c}
	decompressPair(&batch)
	r.Conjugate(&batch[1]) // x^-(3*2^30)
	return z.Mul(&r, &batch[0])
}

// MulBy034 multiplication by sparse element (c0,0,0,c3,c4,0)
func (z *E24) MulBy034(c0, c3, c4 *E4) *E24 {
	var a, b E12
	var h0, h1, hp, hm E4
	a.MulByE2(&z.D0, c0)
	b = z.D1
	h0.Set(c3).Halve()
	h1.Set(c4).Halve()
	hp.Add(&h0, &h1)
	hm.Sub(&h0, &h1)
	b.mulBy01Half(&h0, &h1, &hp, &hm)
	h0.Add(c0, c3).Halve()
	hp.Add(&h0, &h1)
	hm.Sub(&h0, &h1)
	z.D1.Add(&z.D0, &z.D1)
	z.D1.mulBy01Half(&h0, &h1, &hp, &hm)
	z.D1.Sub(&z.D1, &a).Sub(&z.D1, &b)
	z.D0.MulByNonResidue(&b).Add(&z.D0, &a)
	return z
}

// MulBy34 multiplication by sparse element (1,0,0,c3,c4,0)
func (z *E24) MulBy34(c3, c4 *E4) *E24 {
	// (A+Bw)(1+Cw) = A+vBC + (B+AC)w.
	a, b := z.D0, z.D1
	a.MulBy01(c3, c4)
	b.MulBy01(c3, c4).MulByNonResidue(&b)
	z.D0.Add(&z.D0, &b)
	z.D1.Add(&z.D1, &a)
	return z
}

// Mul034By034 multiplication of sparse element (c0,0,0,c3,c4,0) by sparse element (d0,0,0,d3,d4,0)
func Mul034By034(d0, d3, d4, c0, c3, c4 *E4) [5]E4 {
	var z00, tmp, x0, x3, x4, x04, x03, x34 E4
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

	return [5]E4{z00, x3, x34, x03, x04}
}

// Mul34By34 multiplication of sparse element (1,0,0,c3,c4,0) by sparse element (1,0,0,d3,d4,0)
func Mul34By34(d3, d4, c3, c4 *E4) [5]E4 {
	var z00, tmp, x0, x3, x4, x04, x03, x34 E4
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

	return [5]E4{z00, x3, x34, x03, x04}
}

// MulBy01234 multiplies z by an E12 sparse element of the form (x0, x1, x2, x3, x4, 0)
func (z *E24) MulBy01234(x *[5]E4) *E24 {
	var c1, a, b, c, z0, z1 E12
	c0 := &E12{C0: x[0], C1: x[1], C2: x[2]}
	c1.C0 = x[3]
	c1.C1 = x[4]
	a.Add(&z.D0, &z.D1)
	b.Add(c0, &c1)
	a.Mul(&a, &b)
	b.Mul(&z.D0, c0)
	c.Set(&z.D1).MulBy01(&x[3], &x[4])
	z1.Sub(&a, &b)
	z1.Sub(&z1, &c)
	z0.MulByNonResidue(&c)
	z0.Add(&z0, &b)

	z.D0 = z0
	z.D1 = z1

	return z
}

// mulBy01Half multiplies by 2(h0+h1*v) using evaluations at 0, ∞, 1 and -1.
func (x *E12) mulBy01Half(h0, h1, hp, hm *E4) {
	var p0, pi, plus, minus, sum E4
	sum.Add(&x.C0, &x.C2)
	plus.Add(&sum, &x.C1).Mul(&plus, hp)
	minus.Sub(&sum, &x.C1).Mul(&minus, hm)
	p0.Mul(&x.C0, h0).Double(&p0)
	pi.Mul(&x.C2, h1).Double(&pi)
	x.C0.MulByNonResidue(&pi).Add(&x.C0, &p0)
	x.C1.Sub(&plus, &minus).Sub(&x.C1, &pi)
	x.C2.Add(&plus, &minus).Sub(&x.C2, &p0)
}

// MulBy34Half multiplies by (1,0,0,2h0,2h1,0).
func (z *E24) MulBy34Half(h0, h1 *E4) *E24 {
	var hp, hm E4
	hp.Add(h0, h1)
	hm.Sub(h0, h1)
	a, b := z.D0, z.D1
	a.mulBy01Half(h0, h1, &hp, &hm)
	b.mulBy01Half(h0, h1, &hp, &hm)
	b.MulByNonResidue(&b)
	z.D0.Add(&z.D0, &b)
	z.D1.Add(&z.D1, &a)
	return z
}

// decompressPair recovers two Karabina powers with one inversion.
func decompressPair(x *[2]E24) {
	if x[0].D1.C0.IsZero() || x[1].D1.C0.IsZero() {
		// The alternate g2 denominator and identity are handled by the general routine.
		BatchDecompressKarabina(x[:])
		return
	}
	var inv E4
	inv.Mul(&x[0].D1.C0, &x[1].D1.C0)
	inv.Double(&inv).Double(&inv).Inverse(&inv)
	for i := range x {
		a := &x[i]
		var num, tmp, den E4
		den.Mul(&inv, &x[1-i].D1.C0)
		tmp.Square(&a.D0.C1)
		num.Sub(&tmp, &a.D0.C2).Double(&num).Add(&num, &tmp)
		tmp.Square(&a.D1.C2).MulByNonResidue(&tmp)
		a.D1.C1.Add(&num, &tmp).Mul(&a.D1.C1, &den)
		// g0 = 1 + ξ(2g4² - 3g1g2 + g3g5).
		tmp.Mul(&a.D0.C1, &a.D0.C2)
		num.Square(&a.D1.C1).Sub(&num, &tmp).Double(&num).Sub(&num, &tmp)
		tmp.Mul(&a.D1.C0, &a.D1.C2)
		num.Add(&num, &tmp).MulByNonResidue(&num)
		a.D0.C0.SetOne().Add(&a.D0.C0, &num)
	}
}

// CyclotomicCube cubes a unitary element A+Bw using A²-vB²=1.
// Its coefficients are A(4A²-3) and B(4A²-1).
func (z *E24) CyclotomicCube(x *E24) *E24 {
	var t E12
	var one E4
	one.SetOne()
	t.Square(&x.D0).Double(&t).Double(&t)
	t.C0.Sub(&t.C0, &one)
	z.D1.Mul(&x.D1, &t)
	one.Double(&one)
	t.C0.Sub(&t.C0, &one)
	z.D0.Mul(&x.D0, &t)
	return z
}
