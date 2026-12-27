// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package ecdsa

import (
	"bytes"
	std "crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha512"
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fr"
)

func TestInteroperability(t *testing.T) {
	priv, err := GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	buf := priv.Bytes()
	var round PrivateKey
	if _, err := round.SetBytes(buf); err != nil || !bytes.Equal(round.Bytes(), buf) {
		t.Fatal("private key round trip", err)
	}
	goKey, err := std.ParseRawPrivateKey(elliptic.P384(), buf[96:])
	if err != nil {
		t.Fatal(err)
	}
	var pub PublicKey
	if _, err := pub.SetBytes(buf[:96]); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 47, 48, 49, 64} {
		d := sha512.Sum512([]byte{byte(n)})
		sig, err := priv.Sign(d[:n], nil)
		if err != nil {
			t.Fatal(err)
		}
		if !std.Verify(&goKey.PublicKey, d[:n], new(big.Int).SetBytes(sig[:48]), new(big.Int).SetBytes(sig[48:])) {
			t.Fatal("Go rejected signature", n)
		}
		r, s, err := std.Sign(rand.Reader, goKey, d[:n])
		if err != nil {
			t.Fatal(err)
		}
		var pair Signature
		r.FillBytes(pair.R[:])
		s.FillBytes(pair.S[:])
		if ok, err := pub.Verify(pair.Bytes(), d[:n], nil); err != nil || !ok {
			t.Fatal("gnark rejected signature", n, err)
		}
	}
	if _, err := priv.Sign(nil, nil); err == nil {
		t.Fatal("accepted empty digest")
	}
	msg := []byte("P-384 interoperability")
	sig, err := priv.Sign(msg, sha512.New384())
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := pub.Verify(sig, msg, sha512.New384()); err != nil || !ok {
		t.Fatal(err)
	}
	if ok, _ := pub.Verify(sig, []byte("other message"), sha512.New384()); ok {
		t.Fatal("accepted incorrect message")
	}
	buf[0] ^= 1
	if _, err := round.SetBytes(buf); err == nil || !round.Public().Equal(priv.Public()) {
		t.Fatal("mismatched private and public key")
	}
}

func TestRejectedScalars(t *testing.T) {
	var stream bytes.Buffer
	stream.Write(make([]byte, 48))
	stream.Write(fr.Modulus().Bytes())
	var one [48]byte
	one[47] = 1
	stream.Write(one[:])
	p, err := GenerateKey(&stream)
	if err != nil || !bytes.Equal(p.Bytes()[96:], one[:]) {
		t.Fatal("rejection sampling", err)
	}
	if _, err := GenerateKey(&stream); err == nil {
		t.Fatal("accepted empty randomness")
	}
	var pub PublicKey
	if _, err := pub.SetBytes(make([]byte, 96)); err == nil {
		t.Fatal("accepted identity")
	}
	for _, bad := range [][]byte{make([]byte, 95), make([]byte, 96), append(fr.Modulus().Bytes(), one[:]...), append(one[:], fr.Modulus().Bytes()...)} {
		if ok, _ := p.public.Verify(bad, nil, nil); ok {
			t.Fatal("accepted invalid signature")
		}
	}
}
