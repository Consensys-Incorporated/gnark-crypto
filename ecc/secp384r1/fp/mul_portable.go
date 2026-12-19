//go:build (!arm64 && !amd64) || purego

package fp

// Mul sets z = x*y.
func (z *Element) Mul(x, y *Element) *Element { p384Mul(z, x, y); return z }

// Square sets z = x².
func (z *Element) Square(x *Element) *Element { p384Square(z, x); return z }
