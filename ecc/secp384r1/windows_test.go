// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"crypto/ecdh"
	"crypto/sha512"
	"fmt"
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fr"
)

func referencePoint(t *testing.T, k *big.Int) G1Affine {
	t.Helper()
	var scalar big.Int
	scalar.Mod(k, fr.Modulus())
	if scalar.Sign() == 0 {
		return G1Affine{}
	}
	var buf [48]byte
	key, err := ecdh.P384().NewPrivateKey(scalar.FillBytes(buf[:]))
	if err != nil {
		t.Fatal(err)
	}
	var q G1Affine
	if err := q.SetSEC1(key.PublicKey().Bytes()); err != nil {
		t.Fatal(err)
	}
	return q
}

func TestP384Windows(t *testing.T) {
	for _, w := range []uint{4, 5, 6} {
		table := makeGeneratorTable(w)
		for i, row := range table {
			for j := range row {
				k := big.NewInt(int64(j + 1))
				k.Lsh(k, uint(i)*w)
				want := referencePoint(t, k)
				if row[j] != want || (w == generatorWidth && p384GeneratorTable[i][j] != want) {
					t.Fatalf("generator row %d column %d width %d", i, j, w)
				}
			}
		}
	}
	one := big.NewInt(1)
	n := fr.Modulus()
	cases := []*big.Int{big.NewInt(0), one, big.NewInt(-1), n, new(big.Int).Sub(n, one), new(big.Int).Add(n, one), new(big.Int).Lsh(one, 800), new(big.Int).Sub(new(big.Int).Lsh(one, 384), one)}
	for i := range 64 {
		d := sha512.Sum384([]byte{byte(i)})
		cases = append(cases, new(big.Int).SetBytes(d[:]))
	}
	base := referencePoint(t, big.NewInt(13))
	for _, s := range cases {
		want := referencePoint(t, s)
		var q G1Affine
		var j G1Jac
		if *q.ScalarMultiplicationBase(s) != want {
			t.Fatal("fixed", s)
		}
		j.ScalarMultiplicationBase(s)
		if *q.FromJacobian(&j) != want {
			t.Fatal("Jacobian fixed", s)
		}
		k := scalarBytes(s)
		for _, w := range []uint{4, 5} {
			p := variableWindow(&base, &k, w)
			want = referencePoint(t, new(big.Int).Mul(s, big.NewInt(13)))
			if *p.affine(&q) != want {
				t.Fatal("variable", w, s)
			}
		}
	}
}

func BenchmarkWindow(b *testing.B) {
	var keys [64][48]byte
	for i := range keys {
		keys[i] = sha512.Sum384([]byte{byte(i)})
	}
	for _, width := range []uint{4, 5, 6} {
		b.Run(fmt.Sprintf("Fixed%d", width), func(b *testing.B) {
			table := makeGeneratorTable(width)
			var q G1Affine
			i := 0
			for b.Loop() {
				p := fixedWindow(&keys[i], table, width)
				p.affine(&q)
				i = (i + 1) % 64
			}
		})
		if width < 6 {
			b.Run(fmt.Sprintf("Variable%d", width), func(b *testing.B) {
				var q G1Affine
				i := 0
				for b.Loop() {
					p := variableWindow(&g1GenAff, &keys[i], width)
					p.affine(&q)
					i = (i + 1) % 64
				}
			})
		}
	}
}

func makeGeneratorTable(width uint) [][]G1Affine {
	rows := 384/int(width) + 1
	size := 1 << (width - 1)
	all := make([]G1Jac, rows*size)
	base := g1Gen
	for i := 0; i < rows; i++ {
		row := all[i*size : (i+1)*size]
		row[0] = base
		for j := 1; j < size; j++ {
			row[j] = row[j-1]
			row[j].AddAssign(&base)
		}
		for range width {
			base.DoubleAssign()
		}
	}
	points := BatchJacobianToAffineG1(all)
	table := make([][]G1Affine, rows)
	for i := range table {
		table[i] = points[i*size : (i+1)*size]
	}
	return table
}
