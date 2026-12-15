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

// decompressTriple recovers three Karabina powers with one inversion.
func decompressTriple(x *[3]E12) {
	if x[2].C1.B0.IsZero() || x[0].C1.B0.IsZero() || x[1].C1.B0.IsZero() {
		// The alternate g2 denominator and identity are handled by the general routine.
		BatchDecompressKarabina(x[:])
		return
	}
	// Invert the three denominators 4g3 with one inversion and six products.
	var pair, inv E2
	pair.Mul(&x[0].C1.B0, &x[1].C1.B0)
	inv.Mul(&pair, &x[2].C1.B0).Double(&inv).Double(&inv).Inverse(&inv)
	var den [3]E2
	den[2].Mul(&pair, &inv)
	inv.Mul(&inv, &x[2].C1.B0)
	den[0].Mul(&inv, &x[1].C1.B0)
	den[1].Mul(&inv, &x[0].C1.B0)
	for i := range x {
		recoverPower(&x[i], &den[i])
	}
}

func recoverPower(a *E12, inv *E2) {
	var num, tmp E2
	tmp.Square(&a.C0.B1)
	num.Sub(&tmp, &a.C0.B2).Double(&num).Add(&num, &tmp)
	tmp.Square(&a.C1.B2).MulByNonResidue(&tmp)
	a.C1.B1.Add(&num, &tmp).Mul(&a.C1.B1, inv)
	// g0 = 1 + ξ(2g4² - 3g1g2 + g3g5).
	tmp.Mul(&a.C0.B1, &a.C0.B2)
	num.Square(&a.C1.B1).Sub(&num, &tmp).Double(&num).Sub(&num, &tmp)
	tmp.Mul(&a.C1.B0, &a.C1.B2)
	num.Add(&num, &tmp).MulByNonResidue(&num)
	a.C0.B0.SetOne().Add(&a.C0.B0, &num)
}

// cyclotomicPow5 evaluates T₅(A) and B U₄(A) with t = 4A².
func (z *E12) cyclotomicPow5(x *E12) *E12 {
	var t, h E6
	var one E2
	one.SetOne()
	t.Square(&x.C0).Double(&t).Double(&t)
	// h = t² - 3t + 1; the other factor is h - 2(t-2).
	h.Square(&t).Sub(&h, &t).Sub(&h, &t).Sub(&h, &t)
	h.B0.Add(&h.B0, &one)
	z.C1.Mul(&x.C1, &h)
	one.Double(&one)
	t.B0.Sub(&t.B0, &one)
	t.Double(&t)
	h.Sub(&h, &t)
	z.C0.Mul(&x.C0, &h)
	return z
}

// cyclotomicPow7 evaluates T₇(A) and B U₆(A) with t = 4A².
func (z *E12) cyclotomicPow7(x *E12) *E12 {
	var t, h, d E6
	var one E2
	one.SetOne()
	t.Square(&x.C0).Double(&t).Double(&t)
	// d = t² - 4t + 3; h = (t-1)d - t + 2.
	h.Double(&t).Double(&h)
	d.Square(&t).Sub(&d, &h)
	d.B0.Add(&d.B0, &one).Add(&d.B0, &one).Add(&d.B0, &one)
	t.B0.Sub(&t.B0, &one)
	h.Mul(&d, &t).Sub(&h, &t)
	h.B0.Add(&h.B0, &one)
	z.C1.Mul(&x.C1, &h)
	d.Double(&d)
	h.Sub(&h, &d)
	z.C0.Mul(&x.C0, &h)
	return z
}

// ExptHalf raises a cyclotomic element to s/2. The BLS12-381 seed is
// negative and |s|/2 = 2¹⁵ + 2⁴⁷ + 105·2⁵⁶, with 105 = 3·5·7.
func (z *E12) ExptHalf(x *E12) *E12 {
	var t [3]E12
	t[0] = *x
	t[0].nSquareCompressed(15)
	t[1] = t[0]
	t[1].nSquareCompressed(32)
	t[2] = t[1]
	t[2].nSquareCompressed(9)
	decompressTriple(&t)
	a := &t[2]
	a.CyclotomicCube(a).cyclotomicPow5(a).cyclotomicPow7(a)
	z.Mul(&t[0], &t[1]).Mul(z, a)
	return z.Conjugate(z)
}

// Expt set z to xᵗ in E12 and return z
// const t uint64 = 15132376222941642752 // negative
func (z *E12) Expt(x *E12) *E12 {
	var result E12
	result.ExptHalf(x)
	return z.CyclotomicSquare(&result)
}

// MulBy014 multiplication by sparse element (c0, c1, 0, 0, c4)
func (z *E12) MulBy014(c0, c1, c4 *E2) *E12 {

	var h0, h1, hp, hm E2
	h0.Set(c0).Halve()
	h1.Set(c1).Halve()
	hp.Add(&h0, &h1)
	hm.Sub(&h0, &h1)
	var a, b E6
	a.Set(&z.C0)
	a.mulBy01Half(&h0, &h1, &hp, &hm)
	b.Set(&z.C1).MulBy1(c4)
	h1.Add(c1, c4).Halve()
	hp.Add(&h0, &h1)
	hm.Sub(&h0, &h1)
	z.C1.Add(&z.C1, &z.C0)
	z.C1.mulBy01Half(&h0, &h1, &hp, &hm)
	z.C1.Sub(&z.C1, &a).Sub(&z.C1, &b)
	z.C0.MulByNonResidue(&b).Add(&z.C0, &a)
	return z
}

// MulBy01 multiplication by sparse element (c0, c1, 0, 0, 1)
func (z *E12) MulBy01(c0, c1 *E2) *E12 {

	// (A + Bw)(C + vw) = AC + v²B + (BC + vA)w.
	var a, b E6
	a.MulByNonResidue(&z.C0)
	b.MulByNonResidue(&z.C1).MulByNonResidue(&b)
	z.C0.MulBy01(c0, c1).Add(&z.C0, &b)
	z.C1.MulBy01(c0, c1).Add(&z.C1, &a)
	return z
}

// MulBy01Half multiplies by (2c0, 2c1, 0, 0, 1, 0).
func (z *E12) MulBy01Half(c0, c1 *E2) *E12 {

	// (A + Bw)(C + vw) = AC + v²B + (BC + vA)w.
	var a, b E6
	a.MulByNonResidue(&z.C0)
	b.MulByNonResidue(&z.C1).MulByNonResidue(&b)
	var hp, hm E2
	hp.Add(c0, c1)
	hm.Sub(c0, c1)
	z.C0.mulBy01Half(c0, c1, &hp, &hm)
	z.C1.mulBy01Half(c0, c1, &hp, &hm)
	z.C0.Add(&z.C0, &b)
	z.C1.Add(&z.C1, &a)
	return z
}

// Mul014By014 multiplication of sparse element (c0,c1,0,0,c4,0) by sparse element (d0,d1,0,0,d4,0)
func Mul014By014(d0, d1, d4, c0, c1, c4 *E2) [5]E2 {
	var z00, tmp, x0, x1, x4, x04, x01, x14 E2
	x0.Mul(c0, d0)
	x1.Mul(c1, d1)
	x4.Mul(c4, d4)
	tmp.Add(c0, c4)
	x04.Add(d0, d4).
		Mul(&x04, &tmp).
		Sub(&x04, &x0).
		Sub(&x04, &x4)
	tmp.Add(c0, c1)
	x01.Add(d0, d1).
		Mul(&x01, &tmp).
		Sub(&x01, &x0).
		Sub(&x01, &x1)
	tmp.Add(c1, c4)
	x14.Add(d1, d4).
		Mul(&x14, &tmp).
		Sub(&x14, &x1).
		Sub(&x14, &x4)

	z00.MulByNonResidue(&x4).
		Add(&z00, &x0)

	return [5]E2{z00, x01, x1, x04, x14}
}

// MulBy01245 multiplies z by an E12 sparse element of the form (x0, x1, x2, 0, x4, x5)
func (z *E12) MulBy01245(x *[5]E2) *E12 {
	var c1, a, b, c, z0, z1 E6
	c0 := &E6{B0: x[0], B1: x[1], B2: x[2]}
	c1.B1 = x[3]
	c1.B2 = x[4]
	a.Add(&z.C0, &z.C1)
	b.Add(c0, &c1)
	a.Mul(&a, &b)
	b.Mul(&z.C0, c0)
	c.Set(&z.C1).MulBy12(&x[3], &x[4])
	z1.Sub(&a, &b)
	z1.Sub(&z1, &c)
	z0.MulByNonResidue(&c)
	z0.Add(&z0, &b)

	z.C0 = z0
	z.C1 = z1

	return z
}

// mulBy01Half multiplies x by 2(h0+h1*v), given hp=h0+h1 and hm=h0-h1.
// Interpolate the cubic at 0, infinity, 1 and -1, folding v³ into B0.
func (x *E6) mulBy01Half(h0, h1, hp, hm *E2) {
	var p0, pi, plus, minus E2
	plus.Add(&x.B0, &x.B2)
	minus = x.B1
	butterflyE2(&plus, &minus)
	plus.Mul(&plus, hp)
	minus.Mul(&minus, hm)
	p0.Mul(&x.B0, h0).Double(&p0)
	pi.Mul(&x.B2, h1).Double(&pi)
	x.B0.MulByNonResidue(&pi).Add(&x.B0, &p0)
	butterflyE2(&plus, &minus)
	x.B1.Sub(&minus, &pi)
	x.B2.Sub(&plus, &p0)
}

// SquareLine multiplies the square by a normalized line, sharing the cross product.
func (z *E12) SquareLine(c0, c1 *E2) {
	var a, b, t, ab E6
	a.Sub(&z.C0, &z.C1)
	t.MulByNonResidue(&z.C1)
	b.Sub(&z.C0, &t)
	ab.Mul(&z.C0, &z.C1)
	a.Mul(&a, &b).Add(&a, &ab)
	t.MulByNonResidue(&ab)
	a.Add(&a, &t)
	// (a+2ab*w)(C+vw)
	b.MulByNonResidue(&a)
	t.MulByNonResidue(&t).Double(&t)
	var hp, hm E2
	hp.Add(c0, c1)
	hm.Sub(c0, c1)
	a.mulBy01Half(c0, c1, &hp, &hm)
	ab.mulBy01Half(c0, c1, &hp, &hm)
	z.C0.Add(&a, &t)
	z.C1.Double(&ab).Add(&z.C1, &b)
}

// CyclotomicCube cubes a unitary element A+Bw using A²-vB²=1.
// Its coefficients are A(4A²-3) and B(4A²-1).
func (z *E12) CyclotomicCube(x *E12) *E12 {
	var t E6
	var one E2
	one.SetOne()
	t.Square(&x.C0).Double(&t).Double(&t)
	t.B0.Sub(&t.B0, &one)
	z.C1.Mul(&x.C1, &t)
	one.Double(&one)
	t.B0.Sub(&t.B0, &one)
	z.C0.Mul(&x.C0, &t)
	return z
}

// ExptOddAbs raises x to |s|/2¹⁶ = 1 + 2³² + 105·2⁴¹.
func (z *E12) ExptOddAbs(x *E12) *E12 {
	var t [2]E12
	t[0] = *x
	t[0].nSquareCompressed(32)
	t[1] = t[0]
	t[1].nSquareCompressed(9)
	if t[0].C1.B0.IsZero() || t[1].C1.B0.IsZero() {
		BatchDecompressKarabina(t[:])
	} else {
		var inv, u, v E2
		inv.Mul(&t[0].C1.B0, &t[1].C1.B0).Double(&inv).Double(&inv).Inverse(&inv)
		u.Mul(&inv, &t[1].C1.B0)
		v.Mul(&inv, &t[0].C1.B0)
		recoverPower(&t[0], &u)
		recoverPower(&t[1], &v)
	}
	a := &t[1]
	a.CyclotomicCube(a).cyclotomicPow5(a).cyclotomicPow7(a)
	z.Mul(x, &t[0])
	return z.Mul(z, a)
}
