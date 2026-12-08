// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package bls24317

import (
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bls24-317/fp"
	"github.com/consensys/gnark-crypto/ecc/bls24-317/internal/fptower"
)

func TestHashToG2ClearOnce(t *testing.T) {
	dst := []byte("BLS24 hash regression")
	for _, msg := range [][]byte{nil, []byte("abc"), make([]byte, 512)} {
		u, err := fp.Hash(msg, dst, 4)
		if err != nil {
			t.Fatal(err)
		}
		var a, b fptower.E4
		a.B0.A0, a.B1.A0, b.B0.A0, b.B1.A0 = u[0], u[1], u[2], u[3]
		p, q := MapToG2(a), MapToG2(b)
		var want G2Affine
		want.Add(&p, &q)
		got, err := HashToG2(msg, dst)
		if err != nil || !got.Equal(&want) {
			t.Fatalf("HashToG2 mismatch (err %v)", err)
		}
	}
}

func BenchmarkHashToG2(b *testing.B) {
	msg, dst := []byte("message"), []byte("benchmark hash to G2")
	for b.Loop() {
		if _, err := HashToG2(msg, dst); err != nil {
			b.Fatal(err)
		}
	}
}
