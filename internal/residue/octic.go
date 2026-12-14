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
	return descent(b.remainder(pr.Pi, q), pr.Pi)
}

// Joye's I,K,L are the exponents for 1+t, t, and 1+sqrt(2).
// All returned exponents are used modulo 8. Wrapping unsigned arithmetic
// preserves enough low bits for the exact power-of-two divisions.
type octicLaws struct{ I, K, L, d, f, n uint64 }

func lawsOf(v [4]uint64) octicLaws {
	x, y, z, t := v[0], v[1], v[2], v[3]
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

// b - a*q modulo (t^4+1, 2^128).
func (b Vector) remainder(a, q Vector) Vector {
	return Vector{
		b[0].sub(a[0].mul(q[0])).add(a[1].mul(q[3])).add(a[2].mul(q[2])).add(a[3].mul(q[1])),
		b[1].sub(a[0].mul(q[1])).sub(a[1].mul(q[0])).add(a[2].mul(q[3])).add(a[3].mul(q[2])),
		b[2].sub(a[0].mul(q[2])).sub(a[1].mul(q[1])).sub(a[2].mul(q[0])).add(a[3].mul(q[3])),
		b[3].sub(a[0].mul(q[3])).sub(a[1].mul(q[2])).sub(a[2].mul(q[1])).sub(a[3].mul(q[0])),
	}
}

func (a Vector) approx() [4]float64 {
	return [4]float64{a[0].approx(), a[1].approx(), a[2].approx(), a[3].approx()}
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

func (a Vector) divRamified() Vector {
	a[0] = a[0].add(a[1]).sub(a[2]).add(a[3]).half()
	for i := 1; i < 4; i++ {
		a[i] = a[i].sub(a[i-1])
	}
	return a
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
	// 8·ln(1+√2)
	return int(math.Round((math.Log(c-d) - math.Log(c+d)) / 7.0510388))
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
func octicQuotient(b, a [4]float64, limit float64) (q [4]int64, ok bool) {
	x, y, z, w := a[0], a[1], a[2], a[3]
	A, B := x*x-z*z+2*y*w, w*w-y*y+2*x*z
	inv := 1 / (A*A + B*B)
	u, v, s, t := (x*A+z*B)*inv, (-y*A-w*B)*inv, (z*A-x*B)*inv, (y*B-w*A)*inv
	x, y, z, w = b[0], b[1], b[2], b[3]
	values := [4]float64{
		x*u - y*t - z*s - w*v,
		x*v + y*u - z*t - w*s,
		x*s + y*v + z*u - w*t,
		x*t + y*s + z*v + w*u,
	}
	for i, v := range values {
		n := math.Round(v)
		if !(math.Abs(n) < limit) {
			return q, false
		}
		q[i] = int64(n)
	}
	return q, true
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
	den := lawsOf(b.low())
	var j uint64
	for step := 0; step < octicStepLimit; step++ {
		if max(a.width(), b.width()) > octicMaxWidth {
			return 0, false
		}
		if (a[0].Lo^a[1].Lo^a[2].Lo^a[3].Lo)&1 == 0 {
			a = a.divRamified()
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
		small, ok := octicQuotient(b.approx(), a.approx(), float64(uint64(1)<<min(48, 123-a.width())))
		if !ok {
			return 0, false
		}
		var q Vector
		for i, n := range small {
			q[i] = Word{uint64(n), n >> 63}
		}
		r := b.remainder(a, q)
		// Adjacent operands remain coprime. A zero remainder certifies a
		// primary unit; its residual exponents are a0-1 and a3 modulo 8.
		if r == (Vector{}) {
			return int((j + (v[0]-1)*den.K + v[3]*den.L) & 7), true
		}
		num := lawsOf(v)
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
func octicWidth(x, y, z, w int64) int {
	return bits.Len64(uint64((x ^ (x >> 63)) | (y ^ (y >> 63)) | (z ^ (z >> 63)) | (w ^ (w >> 63))))
}

// octicDescent64 runs descent steps on coordinates of magnitude at most 2^54.
// Before each product, the normalized divisor sets a quotient limit so that
// each product fits in 60 magnitude bits and their sum with b fits in int64.
// When a quotient exceeds that limit it hands the current primary operands
// back to the caller with widen set; a and b then hold them.
func octicDescent64(a, b *[4]int64, den *octicLaws, j *uint64, step int) (result int, ok, widen bool, _ int) {
	for ; step < octicStepLimit; step++ {
		x, y, z, w := a[0], a[1], a[2], a[3]
		if octicWidth(x, y, z, w) > 56 {
			return 0, false, true, step
		}
		if (x^y^z^w)&1 == 0 {
			x = (x + y - z + w) >> 1
			y -= x
			z -= y
			w -= z
			*a = [4]int64{x, y, z, w}
			*j += den.I
			continue
		}
		for x&1 == 0 || z&1 != 0 {
			x, y, z, w = y, z, w, -x
			*j += den.K
		}
		if y&1 != 0 {
			if octicPreferInverse(float64(x), float64(y), float64(z), float64(w)) {
				x, y, z, w = y-w-x, x+z-y, y+w-z, z-x-w
				*j += den.L
			} else {
				x, y, z, w = y-w+x, x+z+y, y+w+z, z-x+w
				*j -= den.L
			}
		}
		m := octicBalance(float64(x), float64(y), float64(z), float64(w))
		*j -= uint64(2*m) * den.L
		for ; m > 0; m-- {
			x, y, z, w = 3*x+2*(y-w), 3*y+2*(x+z), 3*z+2*(y+w), 3*w+2*(z-x)
		}
		for ; m < 0; m++ {
			x, y, z, w = 3*x-2*(y-w), 3*y-2*(x+z), 3*z-2*(y+w), 3*w-2*(z-x)
		}
		if (x+y+z+w)&2 != 0 {
			x, y, z, w = -x, -y, -z, -w
			*j += 4 * den.K
		}
		if x == 1 && y == 0 && z == 0 && w == 0 {
			return int(*j & 7), true, false, step
		}
		width := octicWidth(x, y, z, w)
		limit := int64(1) << min(30, 60-width)
		u, v, s, t := b[0], b[1], b[2], b[3]
		q, ok := octicQuotient(
			[4]float64{float64(u), float64(v), float64(s), float64(t)},
			[4]float64{float64(x), float64(y), float64(z), float64(w)}, float64(limit))
		if !ok {
			*a = [4]int64{x, y, z, w}
			return 0, false, true, step
		}
		h, i, k, l := q[0], q[1], q[2], q[3]
		*a = [4]int64{
			u - x*h + y*l + z*k + w*i,
			v - x*i - y*h + z*l + w*k,
			s - x*k - y*i - z*h + w*l,
			t - x*l - y*k - z*i - w*h,
		}
		if *a == ([4]int64{}) {
			return int((*j + (uint64(x)-1)*den.K + uint64(w)*den.L) & 7), true, false, step
		}
		*b = [4]int64{x, y, z, w}
		num := lawsOf([4]uint64{uint64(x), uint64(y), uint64(z), uint64(w)})
		*j += num.reciprocity(*den)
		*den = num
	}
	return 0, false, false, step
}
