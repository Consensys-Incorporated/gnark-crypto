package swiftec

// Dual describes the dual of a rational 2-isogeny. The input curve has
// equation y²=x³+Ax²+Bx. Shift undoes the translation of the kernel point.
type Dual[T any] struct{ A, B, Shift T }

// Edwards describes the SwiftEC source curve and its map to a twisted Edwards group.
type Edwards[T any] struct {
	A, B        T // short Weierstrass coefficients on the source curve
	Conic       Conic[T]
	Shift       T         // source long-model x = short-model x - Shift
	Duals       []Dual[T] // in evaluation order
	MontgomeryB T         // Montgomery u = MontgomeryB * target long-model x
	Doublings   int       // log2(cofactor)
}

// EdwardsPoint clears the cofactor on the short model before traversing the
// dual isogenies. These group homomorphisms commute with scalar multiplication.
// Every dual has degree two, hence acts bijectively between the odd prime subgroups.
func EdwardsPoint[T any, F interface {
	Field[T]
	Halve()
}](u, t *T, p *Edwards[T], sign bool) (ex, ey T) {
	x, y, finite := Decode[T, F](u, t, &p.A, &p.B, nil, &p.Conic, sign)
	if !finite {
		F(&ey).SetOne() // neutral Edwards point at a SwiftEC pole
		return
	}
	return ClearAndMapEdwards[T, F](x, y, &p.A, &p.Shift, &p.MontgomeryB, p.Duals, p.Doublings)
}

// ClearAndMapEdwards doubles a finite short-Weierstrass point to clear the
// cofactor, evaluates the dual isogenies and converts to Edwards coordinates.
func ClearAndMapEdwards[T any, F interface {
	Field[T]
	Halve()
}](x, y T, a, shift, montgomeryB *T, duals []Dual[T], doublings int) (ex, ey T) {
	F(&ey).SetOne()
	var one T
	F(&one).SetOne()
	for range doublings {
		if F(&y).IsZero() {
			return
		}
		var xx, slope, tmp, next T
		F(&xx).Square(&x)
		F(&slope).Double(&xx)
		F(&slope).Add(&slope, &xx)
		F(&slope).Add(&slope, a)
		F(&tmp).Double(&y)
		F(&slope).Div(&slope, &tmp)
		F(&next).Square(&slope)
		F(&tmp).Double(&x)
		F(&next).Sub(&next, &tmp)
		F(&tmp).Sub(&x, &next)
		F(&tmp).Mul(&tmp, &slope)
		F(&y).Sub(&tmp, &y)
		x = next
	}
	F(&x).Sub(&x, shift)
	for _, dual := range duals {
		if F(&x).IsZero() {
			return
		}
		// x'=(x+A+B/x)/4+shift, y'=y*(1-B/x²)/8.
		var inv, quotient, tmp T
		F(&inv).Inverse(&x)
		F(&quotient).Mul(&dual.B, &inv)
		F(&tmp).Mul(&quotient, &inv)
		F(&tmp).Sub(&one, &tmp)
		F(&y).Mul(&y, &tmp)
		for range 3 {
			F(&y).Halve()
		}
		F(&x).Add(&x, &dual.A)
		F(&x).Add(&x, &quotient)
		F(&x).Halve()
		F(&x).Halve()
		F(&x).Add(&x, &dual.Shift)
	}
	// Edwards x=X/Y, y=(u-1)/(u+1). Share the denominator inversion.
	var mont, plus, minus, inv, tmp T
	F(&mont).Mul(montgomeryB, &x)
	F(&plus).Add(&mont, &one)
	F(&minus).Sub(&mont, &one)
	F(&tmp).Mul(&plus, &y)
	if F(&tmp).IsZero() {
		return
	}
	F(&inv).Inverse(&tmp)
	F(&ex).Mul(&x, &plus)
	F(&ex).Mul(&ex, &inv)
	F(&ey).Mul(&minus, &y)
	F(&ey).Mul(&ey, &inv)
	return
}
