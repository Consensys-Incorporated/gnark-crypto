// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp256r1

import (
	"crypto/ecdh"
	"crypto/elliptic"
	"crypto/sha256"
	"math/big"
	"testing"
)

func TestP256GeneratorTable(t *testing.T) {
	base := g1Gen
	for i := range p256GeneratorTable {
		p := base
		var step G1Jac
		step.Double(&base)
		for j := range p256GeneratorTable[i] {
			var q G1Affine
			p256SelectGenerator(&q, &p256GeneratorTable[i], j)
			var selected G1Jac
			selected.FromAffine(&q)
			if !selected.Equal(&p) {
				t.Fatalf("row %d index %d: want [%d * 2^(6*%d)]G", i, j, 2*j+1, i)
			}
			p.AddAssign(&step)
		}
		for range 6 {
			base.DoubleAssign()
		}
	}
}

func TestP256ScalarMultiplicationBase(t *testing.T) {
	n := elliptic.P256().Params().N
	var a G1Affine
	var j G1Jac
	check := func(s *big.Int) {
		t.Helper()
		original := new(big.Int).Set(s)
		k := new(big.Int).Mod(s, n)
		var want, normalized G1Affine
		if k.Sign() != 0 {
			var buf [32]byte
			key, err := ecdh.P256().NewPrivateKey(k.FillBytes(buf[:]))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := want.SetBytes(key.PublicKey().Bytes()[1:]); err != nil {
				t.Fatal(err)
			}
		}
		a.ScalarMultiplicationBase(s)
		j.ScalarMultiplicationBase(s)
		normalized.FromJacobian(&j)
		if a != want || normalized != want || !j.IsOnCurve() || s.Cmp(original) != 0 {
			t.Fatalf("scalar %#x: fixed-base result or input mismatch", original)
		}
		if k.Sign() == 0 && j != g1Infinity {
			t.Fatalf("scalar %#x: noncanonical Jacobian infinity", original)
		}
	}
	// The last add doubles when both operands represent [15 * 2^252]G.
	check(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(30), 252), n))
	for _, multiple := range []int64{-3, -2, -1, 0, 1, 2, 3} {
		for _, delta := range []int64{-1, 0, 1} {
			check(new(big.Int).Add(new(big.Int).Mul(big.NewInt(multiple), n), big.NewInt(delta)))
		}
	}
	for bit := uint(0); bit <= 258; bit++ {
		for _, delta := range []int64{-1, 0, 1} {
			check(new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), bit), big.NewInt(delta)))
		}
	}
	for i := range 128 {
		digest := sha256.Sum256([]byte{byte(i)})
		s := new(big.Int).SetBytes(digest[:])
		check(s)
		s.Lsh(s, 311).Add(s, new(big.Int).SetBytes(digest[:]))
		check(s)
		check(s.Neg(s))
	}
}

func BenchmarkP256ScalarMultiplicationBase(b *testing.B) {
	var scalars [64]big.Int
	var encoded [64][32]byte
	for i := range scalars {
		encoded[i] = sha256.Sum256([]byte{byte(i)})
		scalars[i].SetBytes(encoded[i][:])
	}
	b.Run("gnark-crypto", func(b *testing.B) {
		var p G1Affine
		i := 0
		for b.Loop() {
			p.ScalarMultiplicationBase(&scalars[i])
			i = (i + 1) % len(scalars)
		}
	})
	b.Run("Go", func(b *testing.B) {
		curve := elliptic.P256()
		i := 0
		for b.Loop() {
			curve.ScalarBaseMult(encoded[i][:]) //nolint:staticcheck // Benchmark Go's affine scalar multiplication API directly.
			i = (i + 1) % len(scalars)
		}
	})
}
