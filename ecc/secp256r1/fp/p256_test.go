// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fp

import "testing"

func TestP256FinalReduction(t *testing.T) {
	// Compare raw Montgomery limbs. Converting the result to a big.Int
	// would hide a noncanonical representation of zero at the p boundary.
	oneLimb := Element{1}
	pMinusOne := Element{q0 - 1, q1, q2, q3}
	pMinusTwo := Element{q0 - 2, q1, q2, q3}
	highBit := Element{0, 0, 0, 1 << 63}
	var got, zero Element
	got.Add(&pMinusOne, &oneLimb)
	if got != zero {
		t.Fatalf("(p-1)+1: got %#v, want zero", got)
	}
	got.Double(&highBit)
	if got != One() { // The raw sum is R = 2^256.
		t.Fatalf("2^255 + 2^255: got %#v, want R mod p", got)
	}
	got.Double(&pMinusOne)
	if got != pMinusTwo {
		t.Fatalf("2(p-1): got %#v, want p-2", got)
	}
	got.Sub(&zero, &oneLimb)
	if got != pMinusOne {
		t.Fatalf("0-1: got %#v, want p-1", got)
	}
}
