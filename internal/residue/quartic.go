// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package residue

import "math/bits"

// QuarticPrime describes a primary prime π = Re + Im·i of Z[i] above a
// field prime p ≡ 1 mod 4 and the constants reducing field elements modulo π.
// Fields are limited to p < 2^253 so that every reduced coordinate fits the
// 128-bit magnitude the binary GCD works with.
type QuarticPrime struct {
	// Re, Im are the coordinates of π, reduced modulo 2^128.
	Re, Im Word
	// RecipRe, RecipIm are the little-endian magnitudes of
	// round(2^(64n)·|Re|/p) and round(2^(64n)·|Im|/p), n the limb count.
	RecipRe, RecipIm []uint64
	// NegRe, NegIm record negative coordinates.
	NegRe, NegIm bool
}

// Symbol returns j in [0,3] such that x^((p-1)/4) = ι^j in the field, where ι
// is the image of i modulo π. x is a nonzero little-endian representative
// with at least two limbs. The binary GCD is exact and always terminates.
func (pr *QuarticPrime) Symbol(x []uint64) uint8 {
	// Quotient of x/π = x·(Re - Im·i)/p, rounded to nearest, modulo 2^128.
	qr := roundShift(x, pr.RecipRe)
	if pr.NegRe {
		qr = qr.neg()
	}
	qi := roundShift(x, pr.RecipIm)
	if !pr.NegIm {
		qi = qi.neg()
	}
	// x - q·π modulo 2^128; the true remainder has coordinates below
	// 3/4·(|Re|+|Im|) < 2^127 and is recovered by sign extension.
	re := Word{Lo: x[0], Hi: int64(x[1])}.sub(qr.mul(pr.Re)).add(qi.mul(pr.Im))
	im := qr.mul(pr.Im).add(qi.mul(pr.Re)).neg()
	f := gaussian{intFrom(pr.Re), intFrom(pr.Im)}
	g, e := gaussian{intFrom(re), intFrom(im)}.primary(f)
	// The running character is i^e times (g/f)_4. The operands are coprime
	// since π has prime norm and x is nonzero modulo π. Equal primary
	// operands can therefore only be 1. Their 1-norms fit in 128 bits
	// since the initial complex magnitudes are at most sqrt(p).
	sf, sg := f.size(), g.size()
	for {
		if sf.Mid|sg.Mid == 0 && (sf.Lo|sg.Lo) < 1<<61 {
			return quarticWord64(int64(f.r.Lo), int64(f.i.Lo), int64(g.r.Lo), int64(g.i.Lo), e)
		}
		if sf.Mid == 0 && sf.Lo == 1 || sg.Mid == 0 && sg.Lo == 1 {
			return uint8(e & 3)
		}
		if sf.Mid > sg.Mid || sf.Mid == sg.Mid && sf.Lo > sg.Lo {
			// Biquadratic reciprocity contributes -1 iff both real parts are 3 mod 4.
			e += f.r.Lo & g.r.Lo & 2
			f, g = g, f
			sf = sg
		}
		g = gaussian{g.r.sub(f.r), g.i.sub(f.i)}
		var update uint64
		g, update = g.primary(f)
		e += update
		sg = g.size()
	}
}

// quarticInt is a two's-complement Gaussian coordinate with a guard word for
// subtraction and division by 1+i. Normalized coordinates have magnitude < 2^128.
type quarticInt struct {
	Lo, Mid uint64
	Hi      int64
}

func intFrom(w Word) quarticInt {
	return quarticInt{w.Lo, uint64(w.Hi), w.Hi >> 63}
}

func (a quarticInt) add(b quarticInt) quarticInt {
	lo, c := bits.Add64(a.Lo, b.Lo, 0)
	mid, c := bits.Add64(a.Mid, b.Mid, c)
	return quarticInt{lo, mid, a.Hi + b.Hi + int64(c)}
}

func (a quarticInt) sub(b quarticInt) quarticInt {
	lo, c := bits.Sub64(a.Lo, b.Lo, 0)
	mid, c := bits.Sub64(a.Mid, b.Mid, c)
	return quarticInt{lo, mid, a.Hi - b.Hi - int64(c)}
}

func (a quarticInt) neg() quarticInt { return (quarticInt{}).sub(a) }

func (a quarticInt) shift(k int) quarticInt {
	if k >= 64 {
		if k >= 128 {
			return quarticInt{uint64(a.Hi >> (k - 128)), uint64(a.Hi >> 63), a.Hi >> 63}
		}
		a = quarticInt{a.Mid, uint64(a.Hi), a.Hi >> 63}
		k -= 64
	}
	if k == 0 {
		return a
	}
	return quarticInt{a.Lo>>k | a.Mid<<(64-k), a.Mid>>k | uint64(a.Hi)<<(64-k), a.Hi >> k}
}

type gaussian struct{ r, i quarticInt }

// chi(i) and chi(1+i) as exponents of i for a primary denominator c+di.
// The numerators in the supplementary laws are respectively even and
// divisible by four, so their low bits suffice.
func quarticSupp(c, d uint64) (unit, ramified uint64) {
	return (1 - c) >> 1, (c - d - d*d - 1) >> 2
}

// Strip 2^k = (-i)^k (1+i)^(2k), then at most one more 1+i.
// Rotate the remaining odd element by i^rotation to make it primary.
func (g gaussian) primary(f gaussian) (gaussian, uint64) {
	k := bits.TrailingZeros64(g.r.Lo | g.i.Lo)
	if k == 64 {
		k += bits.TrailingZeros64(g.r.Mid | g.i.Mid)
	}
	r, i := g.r.shift(k), g.i.shift(k)
	unit, ramified := quarticSupp(f.r.Lo, f.i.Lo)
	e := uint64(k) * (2*ramified - unit)
	if r.Lo&i.Lo&1 != 0 {
		r, i = r.add(i).shift(1), i.sub(r).shift(1)
		e += ramified
	}
	if i.Lo&1 != 0 {
		r, i = i.neg(), r
		e -= unit
	}
	if (r.Lo+i.Lo)&2 != 0 {
		r, i = r.neg(), i.neg()
		e -= 2 * unit
	}
	return gaussian{r, i}, e
}

// Primary inputs are both 1 modulo (1+i)^3. The 1-norm orders them
// without squaring either coordinate. For the larger input g,
// removing those three factors after subtraction gives
// |g'| <= (1+sqrt(2))*|g|/sqrt(8) < |g| in complex absolute value.
func (g gaussian) size() quarticInt {
	r, i := g.r, g.i
	if r.Hi < 0 {
		r = r.neg()
	}
	if i.Hi < 0 {
		i = i.neg()
	}
	return r.add(i)
}

// Once both 1-norms are < 2^61, the same reduction fits in signed words,
// including intermediate sums. Complex magnitudes decrease, so all
// subsequent 1-norms are at most sqrt(2) times the starting maximum.
func quarticWord64(fr, fi, gr, gi int64, e uint64) uint8 {
	for {
		if (fi == 0 && fr == 1) || (gi == 0 && gr == 1) {
			return uint8(e & 3)
		}
		if absWord(fr)+absWord(fi) > absWord(gr)+absWord(gi) {
			e += uint64(fr & gr & 2)
			fr, fi, gr, gi = gr, gi, fr, fi
		}
		gr -= fr
		gi -= fi
		k := bits.TrailingZeros64(uint64(gr | gi))
		gr, gi = gr>>k, gi>>k
		unit, ramified := quarticSupp(uint64(fr), uint64(fi))
		e += uint64(k) * (2*ramified - unit)
		if gr&gi&1 != 0 {
			gr, gi = (gr+gi)>>1, (gi-gr)>>1
			e += ramified
		}
		if gi&1 != 0 {
			gr, gi = -gi, gr
			e -= unit
		}
		if (gr+gi)&2 != 0 {
			gr, gi = -gr, -gi
			e -= 2 * unit
		}
	}
}

func absWord(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
