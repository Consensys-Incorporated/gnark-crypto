// Package swiftec implements the experimental, variable-time SwiftEC hash of
// Chávez-Saab, Rodríguez-Henríquez and Tibouchi (ePrint 2022/759, section 5).
//
// The v1 suites expand msg with SHA-256 XMD using the concatenation of
// "gnark-crypto/SwiftEC-v1/", the group identifier, "/", and the application
// DST. Oversize tags use RFC 9380 section 5.3.3. The resulting string contains
// u, then t (big-endian reduction with 128 bits of slack per base coefficient),
// then a byte whose low bit selects LexicographicallyLargest(y). Extension
// coefficients are ordered from the constant term upwards at each tower level.
// The identity is the image of a pole. These are independent experimental
// suites for public inputs, with a 128-bit hash security target.
//
// The original construction requires q = 1 mod 3. This excludes Stark G1.
//
//go:generate python3 params/edwards.py
package swiftec

import (
	"crypto/sha256"
	"errors"

	"github.com/consensys/gnark-crypto/field/hash"
)

// expand uses SHA-256 XMD with 128 bits of reduction slack per coefficient.
// The final byte supplies an independent sign bit. The fixed per-group prefix
// includes the construction version; dst identifies the calling application.
func expand(msg, dst []byte, suite string, fieldBytes, degree int) ([]byte, bool, error) {
	if len(dst) == 0 {
		return nil, false, errors.New("SwiftEC requires a nonempty domain separation tag")
	}
	tag := append([]byte("gnark-crypto/SwiftEC-v1/"+suite+"/"), dst...)
	if len(tag) > 255 {
		d := sha256.Sum256(append([]byte("H2C-OVERSIZE-DST-"), tag...))
		tag = d[:]
	}
	n := 2 * degree * (fieldBytes + 16)
	data, err := hash.ExpandMsgXmd(msg, tag, n+1)
	if err != nil {
		return nil, false, err
	}
	return data[:n], data[n]&1 != 0, nil
}

// Field is the common arithmetic used by the base fields and extension towers.
type Field[T any] interface {
	*T
	Add(*T, *T) *T
	Sub(*T, *T) *T
	Mul(*T, *T) *T
	Square(*T) *T
	Double(*T) *T
	Div(*T, *T) *T
	Inverse(*T) *T
	Neg(*T) *T
	Sqrt(*T) *T
	SetOne() *T
	IsZero() bool
	Legendre() int
	LexicographicallyLargest() bool
}

// Conic describes the rational point X0(u), Y0(u) on the conic for A != 0.
// Coefficients are in ascending order.
type Conic[T any] struct {
	X [3]T
	Y [2]T
}

// Decode returns coordinates on y²=x³+ax+b, or the identity (false) at a
// pole of the parametrization. For a=0 supply lambda²=-3; otherwise supply c.
func Decode[T any, F Field[T]](u, t, a, b, lambda *T, c *Conic[T], sign bool) (x, y T, finite bool) {
	var u2, g, X, Y, Z, tmp T
	F(&u2).Square(u)
	F(&g).Add(&u2, a)
	F(&g).Mul(&g, u)
	F(&g).Add(&g, b)
	if c == nil {
		// X/Z=(g-t²)/(2t), Y/Z=(g+t²)/(2tuλ).
		F(&tmp).Square(t)
		F(&Y).Add(&g, &tmp)
		F(&X).Sub(&g, &tmp)
		F(&Z).Mul(u, lambda)
		F(&X).Mul(&X, &Z)
		F(&Z).Mul(&Z, t)
		F(&Z).Double(&Z)
	} else {
		var x0, y0, h, delta T
		F(&x0).Mul(&c.X[2], u)
		F(&x0).Add(&x0, &c.X[1])
		F(&x0).Mul(&x0, u)
		F(&x0).Add(&x0, &c.X[0])
		F(&y0).Mul(&c.Y[1], u)
		F(&y0).Add(&y0, &c.Y[0])
		F(&h).Double(&u2)
		F(&h).Add(&h, &u2)
		F(&tmp).Double(a)
		F(&tmp).Double(&tmp)
		F(&h).Add(&h, &tmp)
		F(&tmp).Mul(t, &x0)
		F(&delta).Sub(&y0, &tmp)
		F(&X).Square(&delta)
		F(&X).Mul(&X, &h)
		F(&X).Add(&X, &g)
		F(&Z).Mul(&tmp, t)
		F(&Z).Mul(&Z, &h)
		F(&Z).Add(&Z, &x0)
		F(&Y).Mul(&delta, &Z)
		F(&tmp).Mul(t, &X)
		F(&Y).Add(&Y, &tmp)
	}
	// w=2YZ shares one inversion across all three candidate coordinates.
	var w, v, x2, x3 T
	F(&tmp).Double(&Y)
	F(&w).Mul(&tmp, &Z)
	if F(&w).IsZero() {
		return x, y, false
	}
	F(&w).Inverse(&w)
	F(&v).Mul(u, &Y)
	F(&v).Sub(&X, &v)
	F(&v).Mul(&v, &Z)
	F(&x).Mul(&v, &w)
	F(&x2).Add(u, &x)
	F(&x2).Neg(&x2)
	F(&x3).Square(&tmp)
	F(&x3).Mul(&x3, &w)
	F(&x3).Square(&x3)
	F(&x3).Add(&x3, u)
	rhs := func(z *T) (out T) {
		F(&out).Square(z)
		F(&out).Add(&out, a)
		F(&out).Mul(&out, z)
		F(&out).Add(&out, b)
		return
	}
	rad := rhs(&x3)
	if F(&rad).Legendre() >= 0 {
		x = x3
	} else {
		rad = rhs(&x2)
		if F(&rad).Legendre() >= 0 {
			x = x2
		} else {
			rad = rhs(&x)
		}
	}
	F(&y).Sqrt(&rad)
	if F(&y).LexicographicallyLargest() != sign {
		F(&y).Neg(&y)
	}
	return x, y, true
}

// Inputs reduces XMD output into the base-field coefficients of u and t.
// The caller supplies all coefficients of u followed by all coefficients of t.
func Inputs[T any, P interface {
	*T
	SetBytes([]byte) *T
}](msg, dst []byte, suite string, fieldBytes int, coefficients ...*T) (bool, error) {
	data, sign, err := expand(msg, dst, suite, fieldBytes, len(coefficients)/2)
	if err != nil {
		return false, err
	}
	width := fieldBytes + 16
	for _, coefficient := range coefficients {
		P(coefficient).SetBytes(data[:width])
		data = data[width:]
	}
	return sign, nil
}
