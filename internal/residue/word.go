// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package residue

import "math/bits"

// Word is a signed two's-complement integer. Arithmetic wraps modulo 2^128;
// the lifts and descents bound the signed results they reconstruct.
type Word struct {
	Lo uint64
	Hi int64
}

func (x Word) add(y Word) Word {
	lo, carry := bits.Add64(x.Lo, y.Lo, 0)
	return Word{lo, x.Hi + y.Hi + int64(carry)}
}

func (x Word) sub(y Word) Word {
	lo, borrow := bits.Sub64(x.Lo, y.Lo, 0)
	return Word{lo, x.Hi - y.Hi - int64(borrow)}
}

func (x Word) neg() Word { return Word{}.sub(x) }

func (x Word) mul(y Word) Word {
	hi, lo := bits.Mul64(x.Lo, y.Lo)
	return Word{lo, int64(hi + x.Lo*uint64(y.Hi) + uint64(x.Hi)*y.Lo)}
}

func (x Word) half() Word {
	return Word{x.Lo>>1 | uint64(x.Hi)<<63, x.Hi >> 1}
}

func (x Word) approx() float64 {
	return float64(x.Hi+int64(x.Lo>>63))*0x1p64 + float64(int64(x.Lo))
}

// width bounds |x| by 2^width; values below 2^64 in magnitude report 64.
func (x Word) width() int {
	return 64 + bits.Len64(uint64(x.Hi^(x.Hi>>63)))
}

// maxLiftWords bounds len(x)+len(c) in roundShift: six-limb fields with
// five-word reciprocals are the largest supported.
const maxLiftWords = 12

// roundShift returns the low 128 bits of round(x·c / 2^(64·len(x))) for
// little-endian magnitudes x and c, with len(x) ≥ 2.
func roundShift(x, c []uint64) Word {
	var prod [maxLiftWords]uint64
	n := len(x)
	for j, v := range c {
		var carry uint64
		for i, u := range x {
			hi, lo := bits.Mul64(u, v)
			lo, k := bits.Add64(lo, prod[i+j], 0)
			hi += k
			lo, k = bits.Add64(lo, carry, 0)
			prod[i+j] = lo
			carry = hi + k
		}
		prod[j+n] = carry
	}
	lo, carry := bits.Add64(prod[n], prod[n-1]>>63, 0)
	return Word{lo, int64(prod[n+1] + carry)}
}
