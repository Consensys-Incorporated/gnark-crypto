// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"bytes"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
)

func TestHashToG1Icart(t *testing.T) {
	// These vectors were computed with an independent SHA-384 XMD expander,
	// integer modular exponentiation, Icart's affine formula and affine addition.
	dst := []byte("reference")
	for _, tc := range []struct {
		name     string
		msg, dst []byte
		want     point
	}{
		{"empty message", nil, dst, point{
			"0x6bbda0b38be9890418815591bc3a1137b55b43f8519bd0a4b638d3eedd6ca166dc75a00780167dc10ed6eab9bb308d25",
			"0x2ad961632b7f2c5bdf22f40e0f64897df455627d5a903d9fd832c40ba3beeed2e94f164d134427923f30f6d77f19e11a"}},
		{"abc", []byte("abc"), dst, point{
			"0x6d65e39be369fe975ba2c6daa8b0a597e3c67fcbbe74e42b4b24a2a5d959515cca68762891957e22cfb6f622ad90e815",
			"0x81bf79d88d54f7f4d1fce585037d31780f7a46581c5c8df315f302bd1711c7ec185d8c96bc0be283bc60b90a877b9511"}},
		{"binary", []byte{0, 255, 128, 1}, dst, point{
			"0x94b5a022383fec018c9fe2cd8215c9d962844718df14c3ba89ec2f74263e4dca7b5ab52cd5daf2924eb0022f6b473e24",
			"0x97a6fbdff443255eb3e8feeed759bb7e2116f8f1a960193a9012db13ec71b8df75e4f8015621b68ff71a569ac523601e"}},
		{"255-byte prefixed tag", []byte("abc"), bytes.Repeat([]byte("x"), 255-len(icartSuitePrefix)), point{
			"0x74e0a1cd7794765a45a5bd9961869a54777d3d73c435509050902a8370e3089c46569e3a9eed283a9dd5a4cc0bb4f859",
			"0x09f8a8c2defa7a3e2eb59d3f8d1961d52d643c663b57c9dffc7111832184522fff07115272e6a461d2679b5e16fbdb02"}},
		{"256-byte prefixed tag", []byte("abc"), bytes.Repeat([]byte("x"), 256-len(icartSuitePrefix)), point{
			"0x01d811e11c4951d6fb9788721af47d44c3323a1a8b463b3e45799267b76e8410b350e9efcaf4178ba5825a74bad414f5",
			"0xced3d1402c88c2e6c5f67397c5ffe68a303f72ad48540d8668a0497eec08f8977f779f3c0b3ccde24ccc26dc7bacd837"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := HashToG1Icart(tc.msg, tc.dst)
			if err != nil {
				t.Fatal(err)
			}
			g1TestMatchPoint(t, "P", tc.name, tc.want, &got)
		})
	}
	if _, err := HashToG1Icart(nil, nil); err == nil {
		t.Fatal("accepted an empty application domain separation tag")
	}
}

func FuzzIcartMap(f *testing.F) {
	minusOne := fp.NewElement(1)
	minusOne.Neg(&minusOne)
	neg := minusOne.Bytes()
	f.Add([]byte{0})
	f.Add([]byte{1})
	f.Add(neg[:])
	f.Fuzz(func(t *testing.T, raw []byte) {
		var u fp.Element
		u.SetBytes(raw)
		q := icartMap(&u)
		var p G1Affine
		p.FromJacobian(&q)
		if u.IsZero() {
			if !p.IsInfinity() {
				t.Fatal("Icart(0) must be the identity")
			}
			return
		}
		// Icart(u) satisfies the line equation y=ux+(-9-u⁴)/(6u).
		var u4, lhs, rhs fp.Element
		u4.Square(&u).Square(&u4)
		lhs.Mul(&u, &p.X).Sub(&p.Y, &lhs).Mul(&lhs, &u).Double(&lhs)
		fp.MulBy3(&lhs)
		rhs.SetInt64(-9).Sub(&rhs, &u4)
		if p.IsInfinity() || !p.IsOnCurve() || !lhs.Equal(&rhs) {
			t.Fatalf("invalid Icart image for u=%s", u.String())
		}
	})
}

func BenchmarkP384HashToG1(b *testing.B) {
	dst := []byte("P384 benchmark")
	var messages [64][1]byte
	for i := range messages {
		messages[i][0] = byte(i)
	}
	for _, alg := range []struct {
		name string
		hash func([]byte, []byte) (G1Affine, error)
	}{{"Icart", HashToG1Icart}, {"SSWU", HashToG1}} {
		b.Run(alg.name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				if _, err := alg.hash(messages[i%len(messages)][:], dst); err != nil {
					b.Fatal(err)
				}
				i++
			}
		})
	}
}
