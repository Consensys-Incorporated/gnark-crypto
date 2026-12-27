// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package starkcurve

import (
	"bytes"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/stark-curve/fp"
)

func TestHashToG1Icart(t *testing.T) {
	// These vectors were computed with an independent SHA-256 XMD expander,
	// integer modular exponentiation, Icart's affine formula and affine addition.
	dst := []byte("reference")
	for _, tc := range []struct {
		name     string
		msg, dst []byte
		want     point
	}{
		{"empty message", nil, dst, point{
			"0x048fd449293d95f71a9d9bc151925dcd08b783108cb1fb2262fb7eb7332a8b6d",
			"0x05c677ba8157b2d04996363ca17e11ca1376d417fff830160b3ece702fa683e3"}},
		{"abc", []byte("abc"), dst, point{
			"0x04c020e342441ca6704840e295a6e2b980c8de4f02dd16c9930178bf749b5057",
			"0x0677dc33db62e82496287038bfc97577e4acfc33e5c276da9382d8f9ef6429f5"}},
		{"binary", []byte{0, 255, 128, 1}, dst, point{
			"0x0728f00b22f420ee7c79265856ff5c7367d1bce6e40212857abe31f86752355f",
			"0x000097c0307b7abd363c9e966928676cafd39c26920a118fbd8027b07140b00d"}},
		{"255-byte prefixed tag", []byte("abc"), bytes.Repeat([]byte("x"), 255-len(icartSuitePrefix)), point{
			"0x06cd939987b84dca08b839ecd31b4673b7572e6868d81a5102cc6421986bb11f",
			"0x07fa2e92330dd288c7617c23db08ffdc9501a74912d69161c58f74773901ea04"}},
		{"256-byte prefixed tag", []byte("abc"), bytes.Repeat([]byte("x"), 256-len(icartSuitePrefix)), point{
			"0x01b59e6dd1c2d15306e390b5dc382de9eb9a18f5d0d9fd6e3ef6785f9527c0f7",
			"0x0148378a9d7da102d5c1f55bf309d101dd9beaa8f4eefa6b6ffa95832a5c17d4"}},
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
		// Icart(u) is the unique curve point on the line y=ux+(3-u⁴)/(6u).
		var u4, lhs, rhs fp.Element
		u4.Square(&u).Square(&u4)
		lhs.Mul(&u, &p.X).Sub(&p.Y, &lhs).Mul(&lhs, &u).Double(&lhs)
		fp.MulBy3(&lhs)
		rhs.SetUint64(3).Sub(&rhs, &u4)
		if p.IsInfinity() || !p.IsOnCurve() || !lhs.Equal(&rhs) {
			t.Fatalf("invalid Icart image for u=%s", u.String())
		}
	})
}

func BenchmarkStarkHashToG1(b *testing.B) {
	dst := []byte("Stark benchmark")
	var messages [64][1]byte
	for i := range messages {
		messages[i][0] = byte(i)
	}
	for _, alg := range []struct {
		name string
		hash func([]byte, []byte) (G1Affine, error)
	}{{"Icart", HashToG1Icart}, {"SVDW", HashToG1}} {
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
