//go:build !purego

package fp

//go:noescape
func p384MulAsm(z, x, y *Element)

//go:noescape
func p384SquareAsm(z, x *Element)

// Mul sets z = x*y.
func (z *Element) Mul(x, y *Element) *Element { p384MulAsm(z, x, y); return z }

// Square sets z = x².
func (z *Element) Square(x *Element) *Element { p384SquareAsm(z, x); return z }
