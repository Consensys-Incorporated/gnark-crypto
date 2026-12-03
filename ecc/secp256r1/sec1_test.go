// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp256r1

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestCompressedSEC1(t *testing.T) {
	_, g := Generators()
	wire, _ := hex.DecodeString("036b17d1f2e12c4247f8bce6e563a440f277037d812deb33a0f4a13945d898c296")
	if !bytes.Equal(wire, g.BytesSEC1()) {
		t.Fatal("generator encoding")
	}
	var q G1Affine
	if q.SetBytesSEC1(wire) != nil || !q.Equal(&g) {
		t.Fatal("generator decode")
	}
	wire[0] ^= 1
	g.Neg(&g)
	if q.SetBytesSEC1(wire) != nil || !q.Equal(&g) {
		t.Fatal("opposite sign")
	}
	for _, bad := range [][]byte{nil, {0, 0}, {4}, append([]byte{2}, bytes.Repeat([]byte{255}, 32)...)} {
		if q.SetBytesSEC1(bad) == nil || !q.Equal(&g) {
			t.Fatal("invalid input")
		}
	}
	if q.SetBytesSEC1([]byte{0}) != nil || !q.IsInfinity() || !bytes.Equal(q.BytesSEC1(), []byte{0}) {
		t.Fatal("identity")
	}
}
