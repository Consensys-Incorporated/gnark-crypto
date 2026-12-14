// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package config

import (
	"fmt"
	"math/big"
)

// WordLiteral formats a signed 128-bit integer as a residue.Word literal.
type WordLiteral struct {
	Lo string // hexadecimal low word
	Hi string // signed decimal high word
}

// QuarticPrimeData holds the residue.QuarticPrime constants of a field, for
// the twisted Edwards cofactor-4 subgroup test.
type QuarticPrimeData struct {
	Re, Im           WordLiteral
	RecipRe, RecipIm []string
	NegRe, NegIm     bool
}

// OcticPrimeData holds the residue.OcticPrime constants of a field, for the
// twisted Edwards cofactor-8 subgroup test.
type OcticPrimeData struct {
	Pi    [4]WordLiteral
	Recip [4][]string
	Neg   [4]bool
}

var (
	bigOne   = big.NewInt(1)
	bigThree = big.NewInt(3)
)

// smallestNonResidue returns the smallest positive quadratic non-residue modulo p.
func smallestNonResidue(p *big.Int) *big.Int {
	for g := int64(2); ; g++ {
		if legendreSymbol(big.NewInt(g), p) == -1 {
			return big.NewInt(g)
		}
	}
}

// rootOfUnity returns an element of exact order 2^k modulo p, p ≡ 1 mod 2^k.
func rootOfUnity(p *big.Int, k uint) *big.Int {
	var e big.Int
	e.Sub(p, bigOne).Rsh(&e, k)
	return e.Exp(smallestNonResidue(p), &e, p)
}

// roundQuotient returns round(a·2^shift/p) for a ≥ 0.
func roundQuotient(a, p *big.Int, shift uint) *big.Int {
	var q big.Int
	q.Lsh(a, shift)
	q.Add(&q, new(big.Int).Rsh(p, 1))
	return q.Quo(&q, p)
}

func wordLiteral(v *big.Int) WordLiteral {
	var m big.Int
	m.Lsh(bigOne, 128)
	m.Mod(v, &m)
	lo := new(big.Int).And(&m, new(big.Int).SetUint64(^uint64(0))).Uint64()
	hi := int64(new(big.Int).Rsh(&m, 64).Uint64())
	return WordLiteral{Lo: fmt.Sprintf("%#x", lo), Hi: fmt.Sprintf("%d", hi)}
}

func hexLimbs(v *big.Int) []string {
	limbs := bigIntToLimbs(v, (v.BitLen()+63)/64)
	out := make([]string, len(limbs))
	for i, l := range limbs {
		out[i] = fmt.Sprintf("%#x", l)
	}
	return out
}

// newQuarticPrimeData finds a primary prime π = Re + Im·i of norm p and the
// reciprocals reducing n-limb representatives modulo π.
func newQuarticPrimeData(p *big.Int, nLimbs int) *QuarticPrimeData {
	if p.BitLen() > 253 {
		panic("quartic residue symbol requires p < 2^253")
	}
	// Cornacchia: Euclid on (p, sqrt(-1)) down to the first remainder below sqrt(p).
	var a, b, sqrtP big.Int
	a.Set(p)
	b.Set(rootOfUnity(p, 2))
	sqrtP.Sqrt(p)
	for b.Cmp(&sqrtP) > 0 {
		a.Mod(&a, &b)
		a, b = b, a
	}
	var re, im, t big.Int
	re.Set(&b)
	t.Mul(&re, &re).Sub(p, &t)
	im.Sqrt(&t)
	if t.Mul(&im, &im).Add(&t, new(big.Int).Mul(&re, &re)).Cmp(p) != 0 {
		panic("Cornacchia failed to split p over Z[i]")
	}
	// Primary associate: Re odd, Im even and Re+Im ≡ 1 mod 4.
	if im.Bit(0) == 1 {
		re, im = im, re
	}
	if t.Add(&re, &im).And(&t, bigThree).Cmp(bigOne) != 0 {
		re.Neg(&re)
		im.Neg(&im)
	}
	var absRe, absIm big.Int
	absRe.Abs(&re)
	absIm.Abs(&im)
	shift := uint(64 * nLimbs)
	return &QuarticPrimeData{
		Re:      wordLiteral(&re),
		Im:      wordLiteral(&im),
		RecipRe: hexLimbs(roundQuotient(&absRe, p, shift)),
		RecipIm: hexLimbs(roundQuotient(&absIm, p, shift)),
		NegRe:   re.Sign() < 0,
		NegIm:   im.Sign() < 0,
	}
}

// cyclo8 is an element of Z[t]/(t^4+1) with coefficients in ascending powers of t.
type cyclo8 [4]big.Int

func (z *cyclo8) mul(a, b *cyclo8) {
	var acc cyclo8
	var term big.Int
	for i := range a {
		for j := range b {
			term.Mul(&a[i], &b[j])
			if i+j < 4 {
				acc[i+j].Add(&acc[i+j], &term)
			} else {
				acc[i+j-4].Sub(&acc[i+j-4], &term)
			}
		}
	}
	*z = acc
}

func (a *cyclo8) isZero() bool {
	return a[0].Sign() == 0 && a[1].Sign() == 0 && a[2].Sign() == 0 && a[3].Sign() == 0
}

// gaussianNorm returns A+B·i = a·σ5(a), with σ5: t ↦ -t.
func (a *cyclo8) gaussianNorm() (A, B *big.Int) {
	var h big.Int
	A = new(big.Int).Mul(&a[1], &a[3])
	A.Lsh(A, 1)
	A.Add(A, h.Mul(&a[0], &a[0]))
	A.Sub(A, h.Mul(&a[2], &a[2]))
	B = new(big.Int).Mul(&a[0], &a[2])
	B.Lsh(B, 1)
	B.Add(B, h.Mul(&a[3], &a[3]))
	B.Sub(B, h.Mul(&a[1], &a[1]))
	return
}

// adjoint returns adj and N(a) with a·adj = N(a): adj = σ5(a)·(A - B·i).
func (a *cyclo8) adjoint() (adj cyclo8, norm *big.Int) {
	A, B := a.gaussianNorm()
	var h big.Int
	norm = new(big.Int).Mul(A, A)
	norm.Add(norm, h.Mul(B, B))
	for j := range 2 {
		adj[j].Mul(&a[j], A)
		adj[j].Add(&adj[j], h.Mul(&a[j+2], B))
		adj[j+2].Mul(&a[j+2], A)
		adj[j+2].Sub(&adj[j+2], h.Mul(&a[j], B))
	}
	adj[1].Neg(&adj[1])
	adj[3].Neg(&adj[3])
	return
}

// mod returns a - b·round(a/b), rounding each coefficient of a·adj(b)/N(b)
// to nearest. The rounding error has norm at most 1, with equality only at
// half-integer corners where the norm is 1/2, so N(r) < N(b).
func (a *cyclo8) mod(b *cyclo8) cyclo8 {
	adj, norm := b.adjoint()
	half := new(big.Int).Rsh(norm, 1)
	var q, r cyclo8
	q.mul(a, &adj)
	for i := range q {
		q[i].Add(&q[i], half)
		q[i].Div(&q[i], norm)
	}
	r.mul(&q, b)
	for i := range r {
		r[i].Sub(&a[i], &r[i])
	}
	return r
}

// makePrimary replaces a (of odd norm) by its primary associate (Joye, Proposition 1).
func (a *cyclo8) makePrimary() {
	for a[0].Bit(0) == 0 || a[2].Bit(0) != 0 {
		a[0], a[1], a[2], a[3] = a[1], a[2], a[3], a[0]
		a[3].Neg(&a[3])
	}
	if a[1].Bit(0) != 0 {
		// Multiply by (1+sqrt(2))^-1 = -1 + t - t³.
		var s cyclo8
		s[0].Sub(&a[1], &a[3])
		s[1].Add(&a[0], &a[2])
		s[2].Add(&a[1], &a[3])
		s[3].Sub(&a[2], &a[0])
		for i := range a {
			a[i].Sub(&s[i], &a[i])
		}
	}
	sum := uint(1)
	for i := range a {
		sum += 2 * a[i].Bit(1)
	}
	if sum&2 != 0 {
		for i := range a {
			a[i].Neg(&a[i])
		}
	}
}

// newOcticPrimeData finds the primary prime π of Z[ζ8] dividing p and t-ζ,
// ζ a primitive eighth root of unity modulo p, and the reciprocals reducing
// n-limb representatives modulo π.
func newOcticPrimeData(p *big.Int, nLimbs int) *OcticPrimeData {
	zeta := rootOfUnity(p, 3)
	var a, b cyclo8
	a[0].Set(p)
	b[0].Neg(zeta)
	b[1].SetInt64(1)
	for !b.isZero() {
		a, b = b, a.mod(&b)
	}
	pi := a
	pi.makePrimary()
	adj, norm := pi.adjoint()
	if norm.Cmp(p) != 0 {
		panic("octic prime search did not return a prime of norm p")
	}
	// t ≡ ζ modulo π: the descent's root of unity is the one the field tests use.
	var eval, coeff big.Int
	for i := 3; i >= 0; i-- {
		eval.Mul(&eval, zeta).Add(&eval, coeff.Mod(&pi[i], p)).Mod(&eval, p)
	}
	if eval.Sign() != 0 {
		panic("octic prime does not divide t-ζ")
	}
	// The lift leaves coordinates below 3/4·Σ|π_i|; the descent needs them
	// (and π itself) below 2^100 to keep its quotient bound useful.
	var bound big.Int
	for i := range pi {
		bound.Add(&bound, new(big.Int).Abs(&pi[i]))
	}
	if bound.BitLen() > 100 {
		panic("octic prime too large for the 128-bit descent")
	}
	shift := uint(64 * nLimbs)
	var data OcticPrimeData
	for i := range pi {
		data.Pi[i] = wordLiteral(&pi[i])
		data.Recip[i] = hexLimbs(roundQuotient(new(big.Int).Abs(&adj[i]), p, shift))
		data.Neg[i] = adj[i].Sign() < 0
	}
	return &data
}
