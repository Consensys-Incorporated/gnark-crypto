// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"bytes"
	"crypto/elliptic"
	"crypto/sha512"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
)

//nolint:staticcheck // Cross-check the Go SEC 1 codec.
func TestP384SEC1(t *testing.T) {
	std := elliptic.P384()
	for i := range 64 {
		k := sha512.Sum384([]byte{byte(i)})
		x, y := std.ScalarBaseMult(k[:])
		for _, compressed := range []bool{false, true} {
			enc := elliptic.Marshal(std, x, y)
			if compressed {
				enc = elliptic.MarshalCompressed(std, x, y)
			}
			var q G1Affine
			if err := q.SetSEC1(enc); err != nil || !bytes.Equal(q.MarshalSEC1(compressed), enc) {
				t.Fatal(i, err)
			}
		}
	}
	var q G1Affine
	if err := q.SetSEC1([]byte{0}); err != nil || !q.IsInfinity() {
		t.Fatal(err)
	}
	badX := append([]byte{2}, fp.Modulus().Bytes()...)
	for _, buf := range [][]byte{nil, {1}, {0, 0}, badX, append([]byte{4}, make([]byte, 96)...), append([]byte{4}, make([]byte, 95)...), append([]byte{6}, make([]byte, 96)...)} {
		q = g1GenAff
		if q.SetSEC1(buf) == nil || q != g1GenAff {
			t.Fatalf("accepted or mutated on malformed input %x", buf)
		}
	}
	for i := 0; i < 256; i++ {
		buf := make([]byte, 49)
		buf[0] = 2
		buf[48] = byte(i)
		if x, _ := elliptic.UnmarshalCompressed(std, buf); x == nil {
			if q.SetSEC1(buf) == nil {
				t.Fatal("accepted nonsquare")
			}
			return
		}
	}
	t.Fatal("missing nonsquare fixture")
}

func TestP384Domain(t *testing.T) {
	dst := bytes.Repeat([]byte{42}, 256)
	d := sha512.Sum384(append([]byte("H2C-OVERSIZE-DST-"), dst...))
	for _, f := range []func([]byte, []byte) (G1Affine, error){HashToG1, EncodeToG1} {
		a, e := f(nil, dst)
		b, ferr := f(nil, d[:])
		if e != nil || ferr != nil || a != b {
			t.Fatal("oversize DST")
		}
		if _, e = f(nil, nil); e == nil {
			t.Fatal("empty DST")
		}
	}
}
