// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	curve "github.com/consensys/gnark-crypto/ecc/secp384r1"
	sig "github.com/consensys/gnark-crypto/ecc/secp384r1/ecdsa"
	"github.com/consensys/gnark-crypto/ecc/secp384r1/fr"
)

// BenchmarkP384 uses full-width scalars, distinct points, and affine results.
//
//nolint:staticcheck // Compare the standard library's point arithmetic APIs directly.
func BenchmarkP384(b *testing.B) {
	std := elliptic.P384()
	var scalars [64]big.Int
	var encoded [64][48]byte
	var points [64]curve.G1Affine
	var jpoints [64]curve.G1Jac
	var xs, ys [64]*big.Int
	var compressed [64][]byte
	for i := range scalars {
		encoded[i] = sha512.Sum384([]byte{byte(i)})
		scalars[i].SetBytes(encoded[i][:])
		xs[i], ys[i] = std.ScalarBaseMult(encoded[i][:])
		points[i].X.SetBigInt(xs[i])
		points[i].Y.SetBigInt(ys[i])
		jpoints[i].FromAffine(&points[i])
		compressed[i] = points[i].MarshalSEC1(true)
	}
	run := func(name string, f func(int)) {
		b.Run(name, func(b *testing.B) {
			i := 0
			for b.Loop() {
				f(i)
				i = (i + 1) % len(scalars)
			}
		})
	}
	var a curve.G1Affine
	var j curve.G1Jac
	run("Fixed/gnark", func(i int) { a.ScalarMultiplicationBase(&scalars[i]) })
	run("Fixed/go", func(i int) { std.ScalarBaseMult(encoded[i][:]) })
	run("Variable/gnark", func(i int) { a.ScalarMultiplication(&points[(i+1)%64], &scalars[i]) })
	run("Variable/go", func(i int) { k := (i + 1) % 64; std.ScalarMult(xs[k], ys[k], encoded[i][:]) })
	run("AddJac/gnark", func(i int) { j = jpoints[i]; j.AddAssign(&jpoints[(i+1)%64]) })
	run("DoubleJac/gnark", func(i int) { j.Double(&jpoints[i]) })
	run("Compress/gnark", func(i int) { points[i].MarshalSEC1(true) })
	run("Compress/go", func(i int) { elliptic.MarshalCompressed(std, xs[i], ys[i]) })
	run("Decompress/gnark", func(i int) {
		if err := a.SetSEC1(compressed[i]); err != nil {
			b.Fatal(err)
		}
	})
	run("Decompress/go", func(i int) { elliptic.UnmarshalCompressed(std, compressed[i]) })
	key, err := ecdsa.GenerateKey(std, rand.Reader)
	if err != nil {
		b.Fatal(err)
	}
	raw, err := key.Bytes()
	if err != nil {
		b.Fatal(err)
	}
	pk, err := key.PublicKey.Bytes()
	if err != nil {
		b.Fatal(err)
	}
	var priv sig.PrivateKey
	if _, err = priv.SetBytes(append(pk[1:], raw...)); err != nil {
		b.Fatal(err)
	}
	pub := priv.Public()
	var rs, ss [64]*big.Int
	var signatures [64][]byte
	for i := range encoded {
		rs[i], ss[i], err = ecdsa.Sign(rand.Reader, key, encoded[i][:])
		if err != nil {
			b.Fatal(err)
		}
		var s sig.Signature
		rs[i].FillBytes(s.R[:])
		ss[i].FillBytes(s.S[:])
		signatures[i] = s.Bytes()
	}
	run("KeyGen/gnark", func(int) {
		if _, err := sig.GenerateKey(rand.Reader); err != nil {
			b.Fatal(err)
		}
	})
	run("KeyGen/go", func(int) {
		if _, err := ecdsa.GenerateKey(std, rand.Reader); err != nil {
			b.Fatal(err)
		}
	})
	run("Sign/gnark", func(i int) {
		if _, err := priv.Sign(encoded[i][:], nil); err != nil {
			b.Fatal(err)
		}
	})
	run("Sign/go", func(i int) {
		r, s, err := ecdsa.Sign(rand.Reader, key, encoded[i][:])
		if err != nil {
			b.Fatal(err)
		}
		var out sig.Signature
		r.FillBytes(out.R[:])
		s.FillBytes(out.S[:])
		_ = out.Bytes()
	})
	run("Verify/gnark", func(i int) {
		if ok, err := pub.Verify(signatures[i], encoded[i][:], nil); err != nil || !ok {
			b.Fatal(err)
		}
	})
	run("Verify/go", func(i int) {
		r := new(big.Int).SetBytes(signatures[i][:48])
		s := new(big.Int).SetBytes(signatures[i][48:])
		if !ecdsa.Verify(&key.PublicKey, encoded[i][:], r, s) {
			b.Fatal("verify")
		}
	})
	run("HashToG1/gnark", func(i int) {
		if _, err := curve.HashToG1(encoded[i][:], []byte("P384-benchmark-RO")); err != nil {
			b.Fatal(err)
		}
	})
	run("EncodeToG1/gnark", func(i int) {
		if _, err := curve.EncodeToG1(encoded[i][:], []byte("P384-benchmark-NU")); err != nil {
			b.Fatal(err)
		}
	})
	for _, n := range []int{8, 64, 1024} {
		ps := make([]curve.G1Affine, n)
		ks := make([]fr.Element, n)
		for i := range ps {
			var input [4]byte
			binary.BigEndian.PutUint32(input[:], uint32(i))
			k := sha512.Sum384(input[:])
			ks[i].SetBytes(k[:])
			x, y := std.ScalarBaseMult(k[:])
			ps[i].X.SetBigInt(x)
			ps[i].Y.SetBigInt(y)
		}
		run(fmt.Sprintf("MSM%d/gnark", n), func(int) {
			if _, err := j.MultiExp(ps, ks, ecc.MultiExpConfig{NbTasks: 1}); err != nil {
				b.Fatal(err)
			}
		})
	}
}
