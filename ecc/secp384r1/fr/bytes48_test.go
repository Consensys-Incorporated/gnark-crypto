// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fr

import (
	"crypto/sha512"
	"math/big"
	"testing"
)

func TestSetBytes48(t *testing.T) {
	order := Modulus()
	one := big.NewInt(1)
	cases := []*big.Int{new(big.Int), one, new(big.Int).Sub(order, one), order, new(big.Int).Add(order, one), new(big.Int).Sub(new(big.Int).Lsh(one, 384), one)}
	for i := range 32 {
		v := sha512.Sum384([]byte{byte(i)})
		cases = append(cases, new(big.Int).SetBytes(v[:]))
	}
	for _, x := range cases {
		var buf [48]byte
		x.FillBytes(buf[:])
		var z Element
		canonical := z.SetBytes48(&buf)
		var got, want big.Int
		z.BigInt(&got)
		want.Mod(x, order)
		if canonical != (x.Cmp(order) < 0) || got.Cmp(&want) != 0 {
			t.Fatalf("SetBytes48(%x): value %x, canonical %v", x, &got, canonical)
		}
	}
}
