//go:build !purego

package fp

import "golang.org/x/sys/cpu"

var useADX = cpu.X86.HasADX && cpu.X86.HasBMI2

//go:noescape
func p384MulADX(z, x, y *Element)

//go:noescape
func p384SquareADX(z, x *Element)

// Mul sets z = x*y.
func (z *Element) Mul(x, y *Element) *Element {
	if useADX {
		p384MulADX(z, x, y)
	} else {
		p384Mul(z, x, y)
	}
	return z
}

// Square sets z = x².
func (z *Element) Square(x *Element) *Element {
	if useADX {
		p384SquareADX(z, x)
	} else {
		p384Square(z, x)
	}
	return z
}
