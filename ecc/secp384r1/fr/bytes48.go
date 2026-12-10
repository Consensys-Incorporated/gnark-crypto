// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fr

import (
	"encoding/binary"
	"math/bits"
)

// SetBytes48 reduces a 384-bit unsigned big-endian integer modulo the group
// order with a fixed schedule. It reports whether the input was canonical.
func (z *Element) SetBytes48(buf *[48]byte) bool {
	var x, reduced Element
	var borrow uint64
	for i := range x {
		x[i] = binary.BigEndian.Uint64(buf[(5-i)*8:])
		reduced[i], borrow = bits.Sub64(x[i], qElement[i], borrow)
	}
	z.Select(int(borrow), &reduced, &x)
	z.Mul(z, &rSquare)
	return borrow == 1
}
