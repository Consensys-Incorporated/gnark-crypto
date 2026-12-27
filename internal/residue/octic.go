// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package residue

import (
	"math"
	"math/bits"
)

// OcticPrime describes a primary prime π of Z[ζ8] above a field prime
// p ≡ 1 mod 8 and the constants reducing field elements modulo π.
type OcticPrime struct {
	// Pi holds the coefficients of π in ascending powers of ζ8, reduced
	// modulo 2^128.
	Pi Vector
	// Recip[i] is the little-endian magnitude of round(2^(64n)·adj_i/p),
	// where π·adj = p and n is the limb count of the field elements.
	Recip [4][]uint64
	// Neg[i] records a negative adj_i.
	Neg [4]bool
}

// Symbol returns j such that x^((p-1)/8) = ζ^j in the field, where ζ is the
// image of ζ8 modulo π. x is a nonzero little-endian representative with at
// least two limbs. A false result signals that a size or iteration bound of
// the descent was reached; the caller then has to fall back to another method.
func (pr *OcticPrime) Symbol(x []uint64) (int, bool) {
	// Quotient coefficients of x/π rounded to nearest, modulo 2^128: the
	// remainder below is exact once it fits a signed word, which the
	// generator checks for the field.
	var q Vector
	for i := range q {
		q[i] = roundShift(x, pr.Recip[i])
		if pr.Neg[i] {
			q[i] = q[i].neg()
		}
	}
	b := Vector{{Lo: x[0], Hi: int64(x[1])}}
	var r Vector
	r.remainder(&b, &pr.Pi, &q)
	return descent(r, pr.Pi)
}

// Joye's I,K,L are the exponents for 1+t, t, and 1+sqrt(2).
// All returned exponents are used modulo 8. Wrapping unsigned arithmetic
// preserves enough low bits for the exact power-of-two divisions.
type octicLaws struct{ I, K, L, d, f, n uint64 }

func lawsOf(x, y, z, t uint64) octicLaws {
	a := x*x - z*z + 2*y*t
	b := t*t - y*y + 2*x*z
	d := x*y + x*t - y*z + z*t
	f := x*y - x*t + y*z + z*t
	dd := d * d
	return octicLaws{
		I: (a - 1 + b + 6*d + b*b + 2*b*d + (dd * dd >> 1)) >> 3,
		K: (a - 1 + 4*b + 2*b*d + 2*dd) >> 2,
		L: (d - 3*b - b*d - 2*dd) >> 1,
		d: d, f: f, n: a*a + b*b,
	}
}

func (a octicLaws) reciprocity(b octicLaws) uint64 {
	return ((a.n - 1) * (b.n - 1) >> 4) + ((b.d*a.f - a.d*b.f) >> 2)
}

// Vector holds coefficients in ascending powers of a primitive eighth root.
type Vector [4]Word

// remainder sets r to b - a*q modulo (t^4+1, 2^128).
func (r *Vector) remainder(b, a, q *Vector) {
	*r = Vector{
		b[0].sub(a[0].mul(q[0])).add(a[1].mul(q[3])).add(a[2].mul(q[2])).add(a[3].mul(q[1])),
		b[1].sub(a[0].mul(q[1])).sub(a[1].mul(q[0])).add(a[2].mul(q[3])).add(a[3].mul(q[2])),
		b[2].sub(a[0].mul(q[2])).sub(a[1].mul(q[1])).sub(a[2].mul(q[0])).add(a[3].mul(q[3])),
		b[3].sub(a[0].mul(q[3])).sub(a[1].mul(q[2])).sub(a[2].mul(q[1])).sub(a[3].mul(q[0])),
	}
}

func (a Vector) narrow() (r [4]int64, ok bool) {
	for i, v := range a {
		n := int64(v.Lo)
		if v.Hi != n>>63 || n < -(1<<54) || n >= 1<<54 {
			return r, false
		}
		r[i] = n
	}
	return r, true
}

func (a Vector) low() [4]uint64 {
	return [4]uint64{a[0].Lo, a[1].Lo, a[2].Lo, a[3].Lo}
}

func (a Vector) width() int {
	return max(a[0].width(), a[1].width(), a[2].width(), a[3].width())
}

func (a *Vector) divRamified() {
	a[0] = a[0].add(a[1]).sub(a[2]).add(a[3]).half()
	for i := 1; i < 4; i++ {
		a[i] = a[i].sub(a[i-1])
	}
}

// Multiplying by epsilon^-1 gives a shorter vector than multiplying by
// epsilon when x*(y-w)+z*(y+w) is positive. Both choices give primary
// parity, including when rounding changes the sign of this estimate.
func octicPreferInverse(x, y, z, w float64) bool {
	return x*(y-w)+z*(y+w) >= 0
}

// octicBalance returns the number m of factors ε² = 3+2√2 that equalize the
// two complex absolute values of x+yt+zt²+wt³: with
// |σ1|² = C + D√2 and |σ3|² = C - D√2, where C = x²+y²+z²+w² and
// D = x(y-w)+z(y+w), multiplying by ε^(2m) scales their ratio by ε^(8m).
// Remainders of the descent are only small in norm; without this
// normalization a tiny conjugate makes the next quotient's coordinates
// grow beyond the word bounds, since it divides by that conjugate.
func octicBalance(x, y, z, w float64) int {
	c := x*x + y*y + z*z + w*w
	d := (x*(y-w) + z*(y+w)) * math.Sqrt2
	// Already within a factor ε⁴ (rounds to m = 0): the common case.
	const epsilon4 = 33.970562748477
	if c+d <= epsilon4*(c-d) && c-d <= epsilon4*(c+d) {
		return 0
	}
	if c+d <= 0 || c-d <= 0 {
		return 0
	}
	// m = round(log2((c-d)/(c+d)) / (8·log2 ε)); a piecewise-linear log2
	// (error below 0.09) is accurate enough since any m keeps the algebra
	// exact and only the balance of the result depends on it.
	b := math.Float64bits((c - d) / (c + d))
	l := float64(int64(b>>52)-1023) + math.Float64frombits(b&(1<<52-1)|1023<<52) - 1
	return int(math.Round(l / 10.173413))
}

func (a *Vector) makePrimary() (k, l uint64) {
	for a[0].Lo&1 == 0 || a[2].Lo&1 != 0 {
		*a = Vector{a[1], a[2], a[3], a[0].neg()}
		k++
	}
	if a[1].Lo&1 != 0 {
		x, y, z, w := a[0], a[1], a[2], a[3]
		s := Vector{y.sub(w), x.add(z), y.add(w), z.sub(x)}
		if octicPreferInverse(x.approx(), y.approx(), z.approx(), w.approx()) {
			for i := range a {
				a[i] = s[i].sub(a[i])
			}
			l = 1
		} else {
			for i := range a {
				a[i] = s[i].add(a[i])
			}
			l = ^uint64(0)
		}
	}
	// ε² ≡ 1 modulo 2 keeps the parity pattern; the sign is fixed below.
	// l counts the powers of ε removed from a.
	m := octicBalance(a[0].approx(), a[1].approx(), a[2].approx(), a[3].approx())
	l -= uint64(2 * m)
	for ; m != 0; m -= sign(m) {
		x, y, z, w := a[0], a[1], a[2], a[3]
		s := Vector{y.sub(w), x.add(z), y.add(w), z.sub(x)}
		for i := range a {
			s[i] = s[i].add(s[i])
			a[i] = a[i].add(a[i]).add(a[i])
			if m > 0 {
				a[i] = a[i].add(s[i])
			} else {
				a[i] = a[i].sub(s[i])
			}
		}
	}
	if (a[0].Lo+a[1].Lo+a[2].Lo+a[3].Lo)&2 != 0 {
		for i := range a {
			a[i] = a[i].neg()
		}
		k += 4
	}
	return
}

func sign(m int) int {
	if m < 0 {
		return -1
	}
	return 1
}

// Approximate b/a in the power basis via the relative Gaussian norm.
// Rounding only selects an integral multiple to subtract. Reciprocity uses
// the exact integer remainder even if rounding picks a neighboring quotient.
func octicQuotient(bx, by, bz, bw, x, y, z, w, limit float64) (q0, q1, q2, q3 int64, ok bool) {
	A, B := x*x-z*z+2*y*w, w*w-y*y+2*x*z
	inv := 1 / (A*A + B*B)
	u, v, s, t := (x*A+z*B)*inv, (-y*A-w*B)*inv, (z*A-x*B)*inv, (y*B-w*A)*inv
	x, y, z, w = bx, by, bz, bw
	f0 := x*u - y*t - z*s - w*v
	f1 := x*v + y*u - z*t - w*s
	f2 := x*s + y*v + z*u - w*t
	f3 := x*t + y*s + z*v + w*u
	if !(math.Abs(f0) < limit && math.Abs(f1) < limit && math.Abs(f2) < limit && math.Abs(f3) < limit) {
		return 0, 0, 0, 0, false
	}
	// Round half away from zero with truncating conversions, exact below the limit.
	return int64(f0 + math.Copysign(0.5, f0)), int64(f1 + math.Copysign(0.5, f1)),
		int64(f2 + math.Copysign(0.5, f2)), int64(f3 + math.Copysign(0.5, f3)), true
}

const octicStepLimit = 1024

// octicMaxWidth bounds the coordinates of both descent operands by 2^100.
// Below it the quotient limit of a wide step stays at least 2^23.
const octicMaxWidth = 100

// descent computes the octic index for a nonzero residue a modulo a primary
// prime b. A false result signals that a size or iteration bound was reached.
//
// Steps run on int64 coordinates once both operands fit 54 bits and return
// to 128-bit words when a quotient would overflow there.
func descent(a, b Vector) (int, bool) {
	den := lawsOf(b[0].Lo, b[1].Lo, b[2].Lo, b[3].Lo)
	var j uint64
	for step := 0; step < octicStepLimit; step++ {
		if max(a.width(), b.width()) > octicMaxWidth {
			return 0, false
		}
		if (a[0].Lo^a[1].Lo^a[2].Lo^a[3].Lo)&1 == 0 {
			a.divRamified()
			j += den.I
			continue
		}
		k, l := a.makePrimary()
		v := a.low()
		j += k*den.K + l*den.L
		if v[0] == 1 && a[0].Hi == 0 && a[1] == (Word{}) && a[2] == (Word{}) && a[3] == (Word{}) {
			return int(j & 7), true
		}
		// With |a_i| < 2^W and quotient coefficients below 2^(123-W), the
		// remainder b - a*q, a sum of b and four products, fits a signed
		// 128-bit word. Beyond 2^48 the float quotient is no longer rounded
		// to the nearest integer and the remainder may stop shrinking.
		q0, q1, q2, q3, ok := octicQuotient(b[0].approx(), b[1].approx(), b[2].approx(), b[3].approx(),
			a[0].approx(), a[1].approx(), a[2].approx(), a[3].approx(), float64(uint64(1)<<max(0, min(48, 123-a.width()))))
		if !ok {
			return 0, false
		}
		q := Vector{{uint64(q0), q0 >> 63}, {uint64(q1), q1 >> 63}, {uint64(q2), q2 >> 63}, {uint64(q3), q3 >> 63}}
		var r Vector
		r.remainder(&b, &a, &q)
		// Adjacent operands remain coprime. A zero remainder certifies a
		// primary unit; its residual exponents are a0-1 and a3 modulo 8.
		if r == (Vector{}) {
			return int((j + (v[0]-1)*den.K + v[3]*den.L) & 7), true
		}
		num := lawsOf(v[0], v[1], v[2], v[3])
		j += num.reciprocity(den)
		den = num
		if rr, ok := r.narrow(); ok {
			if aa, ok := a.narrow(); ok {
				var res int
				var widen bool
				if res, ok, widen, step = octicDescent64(&rr, &aa, &den, &j, step+1); !widen {
					return res, ok
				}
				// Resume on the operands the narrow steps left, which
				// are small in norm but not in coordinates.
				r, a = fromNarrow(rr), fromNarrow(aa)
			}
		}
		a, b = r, a
	}
	return 0, false
}

func fromNarrow(a [4]int64) Vector {
	return Vector{{uint64(a[0]), a[0] >> 63}, {uint64(a[1]), a[1] >> 63}, {uint64(a[2]), a[2] >> 63}, {uint64(a[3]), a[3] >> 63}}
}

// octicWidth bounds the largest absolute coordinate by 2^width. A negative
// coordinate contributes the bits of its complement, including -1 with width 0.
// octicRotations maps the parity pattern x|y<<1|z<<2|w<<3 of an element of
// odd norm (one or three odd coordinates) to the number of rotations by t,
// (x,y,z,w) ↦ (y,z,w,-x), that make x odd and z even.
var octicRotations = [16]uint8{
	0b0001: 0, 0b0010: 1, 0b0100: 2, 0b1000: 3,
	0b1110: 2, 0b1101: 3, 0b1011: 0, 0b0111: 1,
}

// sel returns a when mask is all ones and b when it is zero.
func sel(mask, a, b int64) int64 {
	return b ^ ((a ^ b) & mask)
}

func octicWidth(x, y, z, w int64) int {
	return bits.Len64(uint64((x ^ (x >> 63)) | (y ^ (y >> 63)) | (z ^ (z >> 63)) | (w ^ (w >> 63))))
}

// octicDescent64 runs descent steps on coordinates of magnitude at most 2^54.
// Before each product, the normalized divisor sets a quotient limit so that
// each product fits in 60 magnitude bits and their sum with b fits in int64.
// When a quotient exceeds that limit it hands the current primary operands
// back to the caller with widen set; a and b then hold them.
func octicDescent64(a, b *[4]int64, den *octicLaws, j *uint64, step int) (result int, ok, widen bool, _ int) {
	x, y, z, w := a[0], a[1], a[2], a[3]
	u, v, s, t := b[0], b[1], b[2], b[3]
	d, e := *den, *j
	for ; step < octicStepLimit; step++ {
		if octicWidth(x, y, z, w) > 56 {
			*a, *b, *den, *j = [4]int64{x, y, z, w}, [4]int64{u, v, s, t}, d, e
			return 0, false, true, step
		}
		if (x^y^z^w)&1 == 0 {
			x = (x + y - z + w) >> 1
			y -= x
			z -= y
			w -= z
			e += d.I
			continue
		}
		// Rotate by t^k until x is odd and z even: k is a function of the
		// parity pattern. Masks replace the data-dependent branches, which
		// the predictor cannot learn on this chain of dependent steps.
		k := int64(octicRotations[x&1|(y&1)<<1|(z&1)<<2|(w&1)<<3])
		m2 := -(k >> 1)
		x, y, z, w = sel(m2, z, x), sel(m2, w, y), sel(m2, -x, z), sel(m2, -y, w)
		m1 := -(k & 1)
		x, y, z, w = sel(m1, y, x), sel(m1, z, y), sel(m1, w, z), sel(m1, -x, w)
		e += uint64(k) * d.K
		// ε^(-1) or ε when y is odd, whichever is shorter.
		me := -(y & 1)
		var sgn int64 = 1
		if !octicPreferInverse(float64(x), float64(y), float64(z), float64(w)) {
			sgn = -1
		}
		x, y, z, w = sel(me, y-w-sgn*x, x), sel(me, x+z-sgn*y, y), sel(me, y+w-sgn*z, z), sel(me, z-x-sgn*w, w)
		e += uint64(sgn) * d.L & uint64(me)
		m := octicBalance(float64(x), float64(y), float64(z), float64(w))
		e -= uint64(2*m) * d.L
		for ; m > 0; m-- {
			x, y, z, w = 3*x+2*(y-w), 3*y+2*(x+z), 3*z+2*(y+w), 3*w+2*(z-x)
		}
		for ; m < 0; m++ {
			x, y, z, w = 3*x-2*(y-w), 3*y-2*(x+z), 3*z-2*(y+w), 3*w-2*(z-x)
		}
		ms := -(((x + y + z + w) >> 1) & 1)
		x, y, z, w = (x^ms)-ms, (y^ms)-ms, (z^ms)-ms, (w^ms)-ms
		e += 4 * d.K & uint64(ms)
		if x == 1 && y == 0 && z == 0 && w == 0 {
			return int(e & 7), true, false, step
		}
		// The ε factors of the normalization may have grown the coordinates
		// past the entry bound; the quotient limit below needs width ≤ 56
		// (products below 2^60, their sum with b below 2^63).
		width := octicWidth(x, y, z, w)
		if width > 56 {
			*a, *b, *den, *j = [4]int64{x, y, z, w}, [4]int64{u, v, s, t}, d, e
			return 0, false, true, step
		}
		limit := int64(1) << min(30, 60-width)
		h, i, k, l, ok := octicQuotient(float64(u), float64(v), float64(s), float64(t),
			float64(x), float64(y), float64(z), float64(w), float64(limit))
		if !ok {
			*a, *b, *den, *j = [4]int64{x, y, z, w}, [4]int64{u, v, s, t}, d, e
			return 0, false, true, step
		}
		u, v, s, t, x, y, z, w = x, y, z, w,
			u-x*h+y*l+z*k+w*i,
			v-x*i-y*h+z*l+w*k,
			s-x*k-y*i-z*h+w*l,
			t-x*l-y*k-z*i-w*h
		if x == 0 && y == 0 && z == 0 && w == 0 {
			return int((e + (uint64(u)-1)*d.K + uint64(t)*d.L) & 7), true, false, step
		}
		num := lawsOf(uint64(u), uint64(v), uint64(s), uint64(t))
		e += num.reciprocity(d)
		d = num
	}
	return 0, false, false, step
}
