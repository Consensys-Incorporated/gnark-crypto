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
	if !bytes.Equal(wire, g.Bytes()) {
		t.Fatal("generator encoding")
	}
	var q G1Affine
	if n, err := q.SetBytes(wire); err != nil || n != len(wire) || !q.Equal(&g) {
		t.Fatal("generator decode")
	}
	wire[0] ^= 1
	g.Neg(&g)
	if n, err := q.SetBytes(wire); err != nil || n != len(wire) || !q.Equal(&g) {
		t.Fatal("opposite sign")
	}
	nonResidue := make([]byte, SizeOfG1AffineCompressed)
	nonResidue[0], nonResidue[len(nonResidue)-1] = 2, 1
	for _, bad := range [][]byte{nil, {2}, {4}, nonResidue, append([]byte{2}, bytes.Repeat([]byte{255}, 32)...)} {
		if n, err := q.SetBytes(bad); err == nil || n != 0 || !q.Equal(&g) {
			t.Fatal("invalid input")
		}
	}
	if n, err := q.SetBytes([]byte{0}); err != nil || n != 1 || !q.IsInfinity() || !bytes.Equal(q.Bytes(), []byte{0}) {
		t.Fatal("identity")
	}
}

func TestSEC1Framing(t *testing.T) {
	_, g := Generators()
	var infinity, q G1Affine
	wire := append(infinity.Bytes(), g.Bytes()...)
	n, err := q.SetBytes(wire)
	if err != nil || n != 1 || !q.IsInfinity() {
		t.Fatal("infinity frame", n, err)
	}
	if n, err := q.SetBytes(wire[n:]); err != nil || n != SizeOfG1AffineCompressed || !q.Equal(&g) {
		t.Fatal("finite frame", n, err)
	}
	stream := bytes.NewBuffer(nil)
	enc := NewEncoder(stream)
	if err := enc.Encode([]G1Affine{infinity, g}); err != nil {
		t.Fatal(err)
	}
	want := append([]byte{0, 0, 0, 2}, wire...)
	if !bytes.Equal(stream.Bytes(), want) || enc.BytesWritten() != int64(len(want)) {
		t.Fatal("point slice encoding")
	}
	dec := NewDecoder(stream)
	var points []G1Affine
	if err := dec.Decode(&points); err != nil || len(points) != 2 || !points[0].IsInfinity() || !points[1].Equal(&g) || dec.BytesRead() != enc.BytesWritten() {
		t.Fatal("point slice decoding", err)
	}
	dec = NewDecoder(bytes.NewReader(wire[1 : len(wire)-1]))
	if err := dec.Decode(&q); err == nil || dec.BytesRead() != int64(len(wire)-2) {
		t.Fatal("truncated finite point", err)
	}
	if err := q.Unmarshal(g.Marshal()); err != nil || !q.Equal(&g) || len(g.Marshal()) != SizeOfG1AffineUncompressed {
		t.Fatal("raw marshal round trip", err)
	}
}
