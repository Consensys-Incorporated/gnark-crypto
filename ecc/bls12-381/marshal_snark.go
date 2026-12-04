// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package bls12381

import (
	"errors"
	"math/big"
	"sync"

	"github.com/consensys/gnark-crypto/ecc/bls12-381/fp"
	"github.com/consensys/gnark-crypto/ecc/bls12-381/internal/fptower"
)

// The joint maps are from https://eprint.iacr.org/2021/1446, sections 3–4
// (homogeneous blocks) and Appendix A (mixed block).
// Fixed-arity proof blocks occupy exactly as many bytes as their individually
// compressed points. A regular block starts with the cube-root rank (0..2)
// in the three spare bits of its first field element. In a triple the third
// coordinate carries the y sign in its high bit. Exceptional blocks use the
// concatenation of native compressed encodings (first bit set).
var errSnarkBlock = errors.New("invalid BLS12-381 proof point block")

// CompressDoubleG1 encodes 2 ordered G1 subgroup points.
func CompressDoubleG1(points *[2]G1Affine) (wire [2 * SizeOfG1AffineCompressed]byte) {
	encodeSnarkG1(wire[:], points[:])
	return
}

// DecompressDoubleG1 reads exactly one block and checks every point's subgroup.
func DecompressDoubleG1(wire []byte) ([2]G1Affine, error) {
	var points [2]G1Affine
	if !decodeSnarkG1(points[:], wire) {
		return [2]G1Affine{}, errSnarkBlock
	}
	return points, nil
}

// CompressTripleG1 encodes 3 ordered G1 subgroup points.
func CompressTripleG1(points *[3]G1Affine) (wire [3 * SizeOfG1AffineCompressed]byte) {
	encodeSnarkG1(wire[:], points[:])
	return
}

// DecompressTripleG1 reads exactly one block and checks every point's subgroup.
func DecompressTripleG1(wire []byte) ([3]G1Affine, error) {
	var points [3]G1Affine
	if !decodeSnarkG1(points[:], wire) {
		return [3]G1Affine{}, errSnarkBlock
	}
	return points, nil
}

func projectSnarkG1(points []G1Affine, fields *[3]fp.Element) bool {
	if len(points) == 3 {
		if points[2].IsInfinity() || points[2].Y.IsZero() {
			return false
		}
		fields[2] = points[2].X
	}
	return batchProjectionG1(&points[0], &points[1], &fields[0], &fields[1])
}

func encodeSnarkG1(wire []byte, points []G1Affine) {
	const width = SizeOfG1AffineCompressed
	var fields [3]fp.Element
	if !projectSnarkG1(points, &fields) {
		for i := range points {
			b := points[i].Bytes()
			copy(wire[i*width:], b[:])
		}
		return
	}
	for i := range points {
		writeG1Coordinate(wire[i*width:], &fields[i])
	}
	wire[0] |= cubeRankG1(&points[1].X) << 5
	if len(points) == 3 && points[2].Y.LexicographicallyLargest() {
		wire[2*width] |= 0x80
	}
}

func decodeSnarkG1(points []G1Affine, wire []byte) bool {
	const width = SizeOfG1AffineCompressed
	if len(wire) != len(points)*width {
		return false
	}
	var fields [3]fp.Element
	if wire[0]&0x80 != 0 {
		for i := range points {
			chunk := wire[i*width : (i+1)*width]
			if chunk[0]&0x80 == 0 {
				return false
			}
			if _, err := points[i].SetBytes(chunk); err != nil {
				return false
			}
		}
		return !projectSnarkG1(points, &fields)
	}
	rank := wire[0] >> 5
	if rank > 2 {
		return false
	}
	tag := rank
	for i := range points {
		var b [width]byte
		copy(b[:], wire[i*width:(i+1)*width])
		switch i {
		case 0:
			b[0] &= 0x1f
		case 2:
			tag |= (b[0] >> 7) << 2
			b[0] &= 0x7f
		}
		if readG1Coordinate(b[:], &fields[i]) != nil {
			return false
		}
	}
	return recoverBatchG1(points, &fields, tag)
}

func writeG1Coordinate(out []byte, x *fp.Element) {
	fp.BigEndian.PutElement((*[fp.Bytes]byte)(out), *x)
}

func readG1Coordinate(in []byte, x *fp.Element) error {
	return x.SetBytesCanonical(in)
}

// The other two roots are ωx and −x−ωx.
func otherCubesG1(x *fp.Element) (y, z fp.Element) {
	y.Mul(x, &thirdRootOneG1)
	z.Add(x, &y).Neg(&z)
	return
}
func cubeRankG1(x *fp.Element) byte {
	y, z := otherCubesG1(x)
	var rank byte
	if x.Cmp(&y) > 0 {
		rank++
	}
	if x.Cmp(&z) > 0 {
		rank++
	}
	return rank
}
func selectCubeG1(x *fp.Element, rank byte) bool {
	if x.IsZero() {
		return rank == 0
	}
	y, z := otherCubesG1(x)
	if x.Cmp(&y) > 0 {
		*x, y = y, *x
	}
	if y.Cmp(&z) > 0 {
		y, z = z, y
	}
	if x.Cmp(&y) > 0 {
		*x, y = y, *x
	}
	switch rank {
	case 0:
	case 1:
		*x = y
	case 2:
		*x = z
	default:
		return false
	}
	return true
}

// χ₂,₃ from Section 2. The common denominator is y₀²−y₁².
func batchProjectionG1(p, q *G1Affine, z0, z1 *fp.Element) bool {
	if p.X.IsZero() || q.X.IsZero() || p.Y.IsZero() || q.Y.IsZero() {
		return false
	}
	var diff, sum, den, cross, mix, v0, v1 fp.Element
	diff.Sub(&p.Y, &q.Y)
	sum.Add(&p.Y, &q.Y)
	den.Mul(&diff, &sum)
	if den.IsZero() {
		return false
	}
	cross.Mul(&p.X, &q.Y)
	mix.Mul(&q.X, &p.Y)
	cross.Sub(&cross, &mix)
	// z0 numerator = x1 [2(x0+x1)(x0*y1−x1*y0) + x0*x1*(y0−y1)].
	mix.Add(&p.X, &q.X).Mul(&mix, &cross).Double(&mix)
	v0.Mul(&p.X, &q.X).Mul(&v0, &diff).Add(&v0, &mix).Mul(&v0, &q.X)
	if v0.IsZero() {
		return false
	}
	// x0³*y1 − x1³*y0 = (y0−y1)*(y0*y1+b).
	v1.Mul(&p.Y, &q.Y).Add(&v1, &bCurveCoeff).Mul(&v1, &diff)
	mix.Mul(&p.X, &q.X).Mul(&mix, &cross).Double(&mix)
	v1.Add(&v1, &mix)
	den.Inverse(&den)
	z0.Mul(&v0, &den)
	z1.Mul(&v1, &den)
	return true
}

func recoverBatchG1(points []G1Affine, f *[3]fp.Element, tag byte) bool {
	n := len(points)
	if n < 2 || tag&3 == 3 || tag >= 8 || (n == 2 && tag >= 4) || f[0].IsZero() {
		return false
	}
	p, q := &points[0], &points[1]
	var num, den, t, tInv, inv, u, v, tmp, g fp.Element
	num.Square(&f[1]).Sub(&num, &bCurveCoeff)
	if num.IsZero() {
		return false
	}
	den.Square(&f[0])
	inv.Mul(&num, &den).Inverse(&inv)
	t.Square(&num).Mul(&t, &inv)
	tInv.Square(&den).Mul(&tInv, &inv)
	// Undo the two conic changes of coordinates.
	u.Mul(&t, &f[0]).Add(&u, &f[0]).Sub(&u, &f[1])
	v.Sub(&f[1], &f[0]).Mul(&v, &t).Add(&v, &f[1])
	tmp.Mul(&t, &u)
	p.Y.Sub(&v, &tmp)
	q.Y.Sub(&v, &u).Mul(&q.Y, &tInv)
	if p.Y.IsZero() || q.Y.IsZero() || p.Y.Equal(&q.Y) || tmp.Neg(&p.Y).Equal(&q.Y) {
		return false
	}
	g.Square(&q.Y).Sub(&g, &bCurveCoeff)
	if g.IsZero() {
		return false
	}
	if n == 2 {
		if q.X.Cbrt(&g) == nil {
			return false
		}
	} else {
		r := &points[2]
		r.X = f[2]
		var h, product, w, w2, w3, k fp.Element
		h.Square(&r.X).Mul(&h, &r.X).Add(&h, &bCurveCoeff)
		if h.IsZero() {
			return false
		}
		// w⁶ = h³g². Then gh/w² is a cube root of g, and w³/(gh) a square root of h.
		product.Mul(&g, &h)
		k.Square(&product).Mul(&k, &h)
		if !sixthRootG1(&w, &k) {
			return false
		}
		w2.Square(&w)
		w3.Mul(&w2, &w)
		inv.Mul(&w2, &product).Inverse(&inv)
		q.X.Square(&product).Mul(&q.X, &inv)
		r.Y.Mul(&w3, &w2).Mul(&r.Y, &inv)
		if r.Y.LexicographicallyLargest() != (tag&4 != 0) {
			r.Y.Neg(&r.Y)
		}
		if !r.IsInSubGroup() {
			return false
		}
	}
	if !selectCubeG1(&q.X, tag&3) {
		return false
	}
	p.X.Mul(&t, &q.X)
	return p.IsInSubGroup() && q.IsInSubGroup()
}

// For BLS12-381, p-1 = 18m and 6*((p+17)/108) = 1 mod m.
// Since 2 is a cubic nonresidue, 2^((p-1)/9) has order nine.
var sixthParametersG1 = sync.OnceValues(func() (*big.Int, fp.Element) {
	p := fp.Modulus()
	var order big.Int
	order.Sub(p, big.NewInt(1)).Quo(&order, big.NewInt(9))
	var unity fp.Element
	unity.Exp(fp.NewElement(2), &order)
	return p.Add(p, big.NewInt(17)).Quo(p, big.NewInt(108)), unity
})

func sixthRootG1(z, x *fp.Element) bool {
	exp, unity := sixthParametersG1()
	z.Exp(*x, exp)
	for range 3 {
		var check fp.Element
		check.Cube(z).Square(&check)
		if check.Equal(x) {
			return true
		}
		z.Mul(z, &unity)
	}
	return false
}

// CompressDoubleG2 encodes 2 ordered G2 subgroup points.
func CompressDoubleG2(points *[2]G2Affine) (wire [2 * SizeOfG2AffineCompressed]byte) {
	encodeSnarkG2(wire[:], points[:])
	return
}

// DecompressDoubleG2 reads exactly one block and checks every point's subgroup.
func DecompressDoubleG2(wire []byte) ([2]G2Affine, error) {
	var points [2]G2Affine
	if !decodeSnarkG2(points[:], wire) {
		return [2]G2Affine{}, errSnarkBlock
	}
	return points, nil
}

// CompressTripleG2 encodes 3 ordered G2 subgroup points.
func CompressTripleG2(points *[3]G2Affine) (wire [3 * SizeOfG2AffineCompressed]byte) {
	encodeSnarkG2(wire[:], points[:])
	return
}

// DecompressTripleG2 reads exactly one block and checks every point's subgroup.
func DecompressTripleG2(wire []byte) ([3]G2Affine, error) {
	var points [3]G2Affine
	if !decodeSnarkG2(points[:], wire) {
		return [3]G2Affine{}, errSnarkBlock
	}
	return points, nil
}

func projectSnarkG2(points []G2Affine, fields *[3]fptower.E2) bool {
	if len(points) == 3 {
		if points[2].IsInfinity() || points[2].Y.IsZero() {
			return false
		}
		fields[2] = points[2].X
	}
	return batchProjectionG2(&points[0], &points[1], &fields[0], &fields[1])
}

func encodeSnarkG2(wire []byte, points []G2Affine) {
	const width = SizeOfG2AffineCompressed
	var fields [3]fptower.E2
	if !projectSnarkG2(points, &fields) {
		for i := range points {
			b := points[i].Bytes()
			copy(wire[i*width:], b[:])
		}
		return
	}
	for i := range points {
		writeG2Coordinate(wire[i*width:], &fields[i])
	}
	wire[0] |= cubeRankG2(&points[1].X) << 5
	if len(points) == 3 && points[2].Y.LexicographicallyLargest() {
		wire[2*width] |= 0x80
	}
}

func decodeSnarkG2(points []G2Affine, wire []byte) bool {
	const width = SizeOfG2AffineCompressed
	if len(wire) != len(points)*width {
		return false
	}
	var fields [3]fptower.E2
	if wire[0]&0x80 != 0 {
		for i := range points {
			chunk := wire[i*width : (i+1)*width]
			if chunk[0]&0x80 == 0 {
				return false
			}
			if _, err := points[i].SetBytes(chunk); err != nil {
				return false
			}
		}
		return !projectSnarkG2(points, &fields)
	}
	rank := wire[0] >> 5
	if rank > 2 {
		return false
	}
	tag := rank
	for i := range points {
		var b [width]byte
		copy(b[:], wire[i*width:(i+1)*width])
		switch i {
		case 0:
			b[0] &= 0x1f
		case 2:
			tag |= (b[0] >> 7) << 2
			b[0] &= 0x7f
		}
		if readG2Coordinate(b[:], &fields[i]) != nil {
			return false
		}
	}
	return recoverBatchG2(points, &fields, tag)
}

func writeG2Coordinate(out []byte, x *fptower.E2) {
	writeG1Coordinate(out[:fp.Bytes], &x.A1)
	writeG1Coordinate(out[fp.Bytes:], &x.A0)
}

func readG2Coordinate(in []byte, x *fptower.E2) error {
	if err := readG1Coordinate(in[:fp.Bytes], &x.A1); err != nil {
		return err
	}
	return readG1Coordinate(in[fp.Bytes:], &x.A0)
}

// The other two roots are ωx and −x−ωx.
func otherCubesG2(x *fptower.E2) (y, z fptower.E2) {
	y.MulByElement(x, &thirdRootOneG1)
	z.Add(x, &y).Neg(&z)
	return
}
func cubeRankG2(x *fptower.E2) byte {
	y, z := otherCubesG2(x)
	var rank byte
	if x.Cmp(&y) > 0 {
		rank++
	}
	if x.Cmp(&z) > 0 {
		rank++
	}
	return rank
}
func selectCubeG2(x *fptower.E2, rank byte) bool {
	if x.IsZero() {
		return rank == 0
	}
	y, z := otherCubesG2(x)
	if x.Cmp(&y) > 0 {
		*x, y = y, *x
	}
	if y.Cmp(&z) > 0 {
		y, z = z, y
	}
	if x.Cmp(&y) > 0 {
		*x, y = y, *x
	}
	switch rank {
	case 0:
	case 1:
		*x = y
	case 2:
		*x = z
	default:
		return false
	}
	return true
}

// χ₂,₃ from Section 2. The common denominator is y₀²−y₁².
func batchProjectionG2(p, q *G2Affine, z0, z1 *fptower.E2) bool {
	if p.X.IsZero() || q.X.IsZero() || p.Y.IsZero() || q.Y.IsZero() {
		return false
	}
	var diff, sum, den, cross, mix, v0, v1 fptower.E2
	diff.Sub(&p.Y, &q.Y)
	sum.Add(&p.Y, &q.Y)
	den.Mul(&diff, &sum)
	if den.IsZero() {
		return false
	}
	cross.Mul(&p.X, &q.Y)
	mix.Mul(&q.X, &p.Y)
	cross.Sub(&cross, &mix)
	// z0 numerator = x1 [2(x0+x1)(x0*y1−x1*y0) + x0*x1*(y0−y1)].
	mix.Add(&p.X, &q.X).Mul(&mix, &cross).Double(&mix)
	v0.Mul(&p.X, &q.X).Mul(&v0, &diff).Add(&v0, &mix).Mul(&v0, &q.X)
	if v0.IsZero() {
		return false
	}
	// x0³*y1 − x1³*y0 = (y0−y1)*(y0*y1+b).
	v1.Mul(&p.Y, &q.Y).Add(&v1, &bTwistCurveCoeff).Mul(&v1, &diff)
	mix.Mul(&p.X, &q.X).Mul(&mix, &cross).Double(&mix)
	v1.Add(&v1, &mix)
	den.Inverse(&den)
	z0.Mul(&v0, &den)
	z1.Mul(&v1, &den)
	return true
}

func recoverBatchG2(points []G2Affine, f *[3]fptower.E2, tag byte) bool {
	n := len(points)
	if n < 2 || tag&3 == 3 || tag >= 8 || (n == 2 && tag >= 4) || f[0].IsZero() {
		return false
	}
	p, q := &points[0], &points[1]
	var num, den, t, tInv, inv, u, v, tmp, g fptower.E2
	num.Square(&f[1]).Sub(&num, &bTwistCurveCoeff)
	if num.IsZero() {
		return false
	}
	den.Square(&f[0])
	inv.Mul(&num, &den).Inverse(&inv)
	t.Square(&num).Mul(&t, &inv)
	tInv.Square(&den).Mul(&tInv, &inv)
	// Undo the two conic changes of coordinates.
	u.Mul(&t, &f[0]).Add(&u, &f[0]).Sub(&u, &f[1])
	v.Sub(&f[1], &f[0]).Mul(&v, &t).Add(&v, &f[1])
	tmp.Mul(&t, &u)
	p.Y.Sub(&v, &tmp)
	q.Y.Sub(&v, &u).Mul(&q.Y, &tInv)
	if p.Y.IsZero() || q.Y.IsZero() || p.Y.Equal(&q.Y) || tmp.Neg(&p.Y).Equal(&q.Y) {
		return false
	}
	g.Square(&q.Y).Sub(&g, &bTwistCurveCoeff)
	if g.IsZero() {
		return false
	}
	if n == 2 {
		if q.X.Cbrt(&g) == nil {
			return false
		}
	} else {
		r := &points[2]
		r.X = f[2]
		var h, product, w, w2, w3, k fptower.E2
		h.Square(&r.X).Mul(&h, &r.X).Add(&h, &bTwistCurveCoeff)
		if h.IsZero() {
			return false
		}
		// w⁶ = h³g². Then gh/w² is a cube root of g, and w³/(gh) a square root of h.
		product.Mul(&g, &h)
		k.Square(&product).Mul(&k, &h)
		if !sixthRootG2(&w, &k) {
			return false
		}
		w2.Square(&w)
		w3.Mul(&w2, &w)
		inv.Mul(&w2, &product).Inverse(&inv)
		q.X.Square(&product).Mul(&q.X, &inv)
		r.Y.Mul(&w3, &w2).Mul(&r.Y, &inv)
		if r.Y.LexicographicallyLargest() != (tag&4 != 0) {
			r.Y.Neg(&r.Y)
		}
		if !r.IsInSubGroup() {
			return false
		}
	}
	if !selectCubeG2(&q.X, tag&3) {
		return false
	}
	p.X.Mul(&t, &q.X)
	return p.IsInSubGroup() && q.IsInSubGroup()
}

func sixthRootG2(z, x *fptower.E2) bool {

	var c, check fptower.E2
	if c.Cbrt(x) == nil {
		return false
	}
	z.Sqrt(&c)
	check.Square(z)
	return check.Equal(&c)
}

// Appendix A of ePrint 2021/1446 specializes the generalized Kummer
// surface to this twist, with b = 4(1+i) and i² = −1.
var projectionPolys = sync.OnceValue(func() [5][]fp.Element {
	six := fp.NewElement(6)
	var k fp.Element
	k.Sqrt(&six)
	if k.LexicographicallyLargest() {
		k.Neg(&k)
	}
	// Each pair denotes a*k+b, in ascending polynomial order.
	rows := [5][][2]int64{
		{{0, -6}, {18, -6}, {0, -78}, {42, -78}},
		{{-3, 0}, {0, 18}, {-9, 18}},
		{{-3, 0}, {0, 30}, {-24, 30}, {0, 6}, {3, 6}},
		{{0, -6}, {6, -6}},
		{{-1, 0}, {4, 0}, {-1, 0}},
	}
	var coeff [5][]fp.Element
	for r, row := range rows {
		for _, ab := range row {
			var a, b fp.Element
			a.SetInt64(ab[0])
			b.SetInt64(ab[1])
			a.Mul(&a, &k).Add(&a, &b)
			coeff[r] = append(coeff[r], a)
		}
	}
	return coeff
})

type subfieldChart struct{ f0, f1, g0, g1, l, alpha, det fp.Element }

func (c *subfieldChart) evaluate(t *fp.Element) {
	var one = fp.One()
	var sq fp.Element
	sq.Square(t)
	c.alpha.Double(&sq).Add(&c.alpha, &sq).Sub(&c.alpha, &one)
	dest := [...]*fp.Element{&c.f0, &c.f1, &c.g0, &c.g1, &c.l}
	for i, row := range projectionPolys() {
		z := dest[i]
		*z = row[len(row)-1]
		for j := len(row) - 2; j >= 0; j-- {
			z.Mul(z, t).Add(z, &row[j])
		}
	}
	c.f1.Mul(&c.f1, &c.alpha)
	c.g1.Mul(&c.g1, &c.alpha)
	c.l.Mul(&c.l, &c.alpha)
	var tmp fp.Element
	c.det.Mul(&c.f0, &c.g1).Sub(&c.det, tmp.Mul(&c.f1, &c.g0))
}
func (p *G2Affine) subfieldProject() (z0, z1 fp.Element, ok bool) {
	if p.X.A1.IsZero() {
		return
	}
	var t, den, tmp fp.Element
	t.Div(&p.X.A0, &p.X.A1)
	var c subfieldChart
	c.evaluate(&t)
	den.Mul(&c.g0, &p.Y.A0).Add(&den, tmp.Mul(&c.g1, &p.Y.A1))
	if den.IsZero() || c.l.IsZero() || c.det.IsZero() {
		return
	}
	den.Inverse(&den)
	z0.Mul(&c.f0, &p.Y.A0).Add(&z0, tmp.Mul(&c.f1, &p.Y.A1)).Mul(&z0, &den)
	z1.Mul(&c.l, &den)
	six := fp.NewElement(6)
	tmp.Square(&z1).Mul(&tmp, &six).Add(&tmp, &z0)
	return z0, z1, !tmp.IsZero()
}

// CompressMixedG1G2 encodes a G1 and a G2 subgroup point using Appendix A of
// ePrint 2021/1446. Wire order is the two G2 chart coordinates followed by
// the G1 x-coordinate. Exceptional inputs use native compressed G2 then G1.
func CompressMixedG1G2(p *G1Affine, q *G2Affine) (wire [3 * fp.Bytes]byte) {
	z0, z1, ok := q.subfieldProject()
	if !ok || p.IsInfinity() || p.Y.IsZero() {
		b, a := q.Bytes(), p.Bytes()
		copy(wire[:], b[:])
		copy(wire[2*fp.Bytes:], a[:])
		return
	}
	writeG1Coordinate(wire[:], &z0)
	writeG1Coordinate(wire[fp.Bytes:], &z1)
	writeG1Coordinate(wire[2*fp.Bytes:], &p.X)
	wire[0] |= cubeRankG1(&q.X.A1) << 5
	if p.Y.LexicographicallyLargest() {
		wire[2*fp.Bytes] |= 0x80
	}
	return
}

// DecompressMixedG1G2 recovers both ordered points with one shared base-field
// sixth root on the regular chart. It checks canonical encodings and subgroups.
func DecompressMixedG1G2(in []byte) (G1Affine, G2Affine, error) {
	var p G1Affine
	var q G2Affine
	var wire [3 * fp.Bytes]byte
	if len(in) != len(wire) {
		return G1Affine{}, G2Affine{}, errSnarkBlock
	}
	copy(wire[:], in)
	if wire[0]&0x80 != 0 {
		if wire[2*fp.Bytes]&0x80 == 0 {
			return G1Affine{}, G2Affine{}, errSnarkBlock
		}
		if _, err := q.SetBytes(wire[:2*fp.Bytes]); err != nil {
			return G1Affine{}, G2Affine{}, err
		}
		if _, err := p.SetBytes(wire[2*fp.Bytes:]); err != nil {
			return G1Affine{}, G2Affine{}, err
		}
		if !p.IsInfinity() && !p.Y.IsZero() {
			if _, _, ok := q.subfieldProject(); ok {
				return G1Affine{}, G2Affine{}, errSnarkBlock
			}
		}
		return p, q, nil
	}
	rank := wire[0] >> 5
	sign := wire[2*fp.Bytes]&0x80 != 0
	wire[0] &= 0x1f
	wire[2*fp.Bytes] &= 0x7f
	var z0, z1 fp.Element
	if rank > 2 || readG1Coordinate(wire[:fp.Bytes], &z0) != nil || readG1Coordinate(wire[fp.Bytes:2*fp.Bytes], &z1) != nil || readG1Coordinate(wire[2*fp.Bytes:], &p.X) != nil {
		return G1Affine{}, G2Affine{}, errSnarkBlock
	}
	chart, ok := decodeChartFractions(&z0, &z1)
	if !ok {
		return G1Affine{}, G2Affine{}, errSnarkBlock
	}
	var h fp.Element
	h.Square(&p.X).Mul(&h, &p.X).Add(&h, &bCurveCoeff)
	if h.IsZero() || !chart.recover(&p.Y, &q, &h, rank) {
		return G1Affine{}, G2Affine{}, errSnarkBlock
	}
	if p.Y.LexicographicallyLargest() != sign {
		p.Y.Neg(&p.Y)
	}
	if !p.IsInSubGroup() || !q.IsInSubGroup() {
		return G1Affine{}, G2Affine{}, errSnarkBlock
	}
	return p, q, nil
}

// All fractions share factors. On the regular chart the denominators are nonzero.
type chartFractions struct {
	tNum, tDen fp.Element // t = tNum/tDen
	y0, y1     fp.Element // q.Y = (y0,y1)*yFactor/gDen
	gNum, gDen fp.Element // q.X.A1³ = gNum*tDen²/gDen
	yFactor    fp.Element
}

// homogeneousSum evaluates d^m*f(n/d) against the monomials
// d^m, n*d^(m-1), ..., n^m. Coefficients are in ascending order.
func homogeneousSum(coeff, monomials []fp.Element) (sum fp.Element) {
	sum.Mul(&coeff[0], &monomials[0])
	for i := 1; i < len(coeff); i++ {
		var term fp.Element
		sum.Add(&sum, term.Mul(&coeff[i], &monomials[i]))
	}
	return
}

func decodeChartFractions(z0, z1 *fp.Element) (c chartFractions, ok bool) {
	if z1.IsZero() {
		return
	}
	var sixZ1Sq fp.Element
	one := fp.One()
	six := fp.NewElement(6)
	sixZ1Sq.Square(z1).Mul(&sixZ1Sq, &six)
	c.tDen.Add(z0, &sixZ1Sq).Double(&c.tDen).Neg(&c.tDen)
	if c.tDen.IsZero() {
		return
	}
	c.tNum.Square(z0).Add(&c.tNum, sixZ1Sq.Double(&sixZ1Sq)).Sub(&c.tNum, &one)

	// Write t=N/D and alpha(t)=3t²-1. The chart determinant factors as
	// -3*sqrt(6)*alpha(t)*(t²+1)*l(t). Cancel l only on the regular chart.
	var quad [3]fp.Element
	quad[0].Square(&c.tDen)
	quad[1].Mul(&c.tNum, &c.tDen)
	quad[2].Square(&c.tNum)
	var norm, alpha, delta fp.Element
	norm.Add(&quad[2], &quad[0])
	alpha.Double(&quad[2]).Add(&alpha, &quad[2]).Sub(&alpha, &quad[0])
	delta.Double(&quad[1]).Double(&delta)
	// l=0 iff alpha=0 or N²-4ND+D²=0. N²+D² is nonzero since -1 is nonsquare.
	if alpha.IsZero() || norm.Equal(&delta) {
		return
	}

	var quart [5]fp.Element
	quart[0].Square(&quad[0])
	quart[1].Mul(&quad[0], &quad[1])
	quart[2].Square(&quad[1])
	quart[3].Mul(&quad[1], &quad[2])
	quart[4].Square(&quad[2])
	polys := projectionPolys()
	// After cancellation y0 and y1 have a common denominator S. The first
	// numerator has a factor alpha because f1 and g1 contain it.
	f0 := homogeneousSum(polys[0], quart[:])
	f1 := homogeneousSum(polys[1], quad[:])
	g0 := homogeneousSum(polys[2], quart[:])
	g1 := homogeneousSum(polys[3], quad[:])
	c.y0.Mul(z0, &g1).Sub(&c.y0, &f1).Mul(&c.y0, &alpha)
	c.y1.Mul(z0, &g0).Sub(&f0, &c.y1)
	var yDen fp.Element
	yDen.Mul(z1, &polys[2][0]).Mul(&yDen, &alpha).Mul(&yDen, &norm) // g0(0) = -3*sqrt(6)
	c.yFactor.Mul(&yDen, &alpha)
	c.gDen.Mul(&yDen, &c.yFactor)
	var offset fp.Element
	offset.Square(&yDen).Mul(&offset, &bTwistCurveCoeff.A1)
	c.gNum.Mul(&c.y0, &c.y1).Double(&c.gNum).Sub(&c.gNum, &offset)
	return c, !c.gNum.IsZero()
}

// p-1 = 18m with gcd(m,6)=1 and m ≡ 5 mod 6. For a sixth power k,
// e = (5m-1)/6 gives k^(6e+1) in the cube roots of unity. Multiplication
// by a ninth root of unity selects a reciprocal sixth root of k.
var inverseSixthExponent = sync.OnceValue(func() *big.Int {
	p := fp.Modulus()
	return p.Mul(p, big.NewInt(5)).Sub(p, big.NewInt(23)).Quo(p, big.NewInt(108))
})

func inverseSixthRootFp(x *fp.Element) (r, invX fp.Element, ok bool) {
	r.Exp(*x, inverseSixthExponent())
	_, unity := sixthParametersG1()
	for range 3 {
		invX.Square(&r).Mul(&invX, &r).Square(&invX)
		var check fp.Element
		if check.Mul(&invX, x).IsOne() {
			return r, invX, true
		}
		r.Mul(&r, &unity)
	}
	return
}

func (c *chartFractions) recover(y *fp.Element, q *G2Affine, h *fp.Element, rank byte) bool {
	// L = tDen*gDen and a = gNum*L² = q.X.A1³*gDen³.
	var l, a, ah, k fp.Element
	l.Mul(&c.tDen, &c.gDen)
	a.Square(&l).Mul(&a, &c.gNum)
	ah.Mul(&a, h)
	k.Square(&ah).Mul(&k, h)
	r, invK, ok := inverseSixthRootFp(&k)
	if !ok {
		return false
	}

	// r^6 = 1/(a²h³), hence ah*r² cubes to a, and ah²*r³ squares to h.
	var xScaled, r2 fp.Element
	r2.Square(&r)
	xScaled.Mul(&ah, &r2)
	y.Mul(&xScaled, h).Mul(y, &r)

	// Recover 1/L from 1/k: (ah³)(gNum*L)/k = 1/L.
	var invL, invGDen, invYDen fp.Element
	invL.Square(h).Mul(&invL, &ah).Mul(&invL, &c.gNum).Mul(&invL, &l).Mul(&invL, &invK)
	invGDen.Mul(&invL, &c.tDen)
	q.X.A1.Mul(&xScaled, &invGDen)
	// gDen = yDen² * alpha. The numerator of 1/yDen was retained by the chart.
	invYDen.Mul(&c.yFactor, &invGDen)
	q.Y.A0.Mul(&c.y0, &invYDen)
	q.Y.A1.Mul(&c.y1, &invYDen)
	if !selectCubeG1(&q.X.A1, rank) {
		return false
	}
	var t fp.Element
	t.Mul(&c.tNum, &c.gDen).Mul(&t, &invL)
	q.X.A0.Mul(&q.X.A1, &t)
	return true
}
