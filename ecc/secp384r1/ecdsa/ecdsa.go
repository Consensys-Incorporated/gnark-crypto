// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

// Package ecdsa implements ECDSA over NIST P-384 with fixed-width r || s signatures.
package ecdsa

import (
	"bytes"

	"crypto/rand"
	"errors"
	"hash"
	"io"
	"math/big"

	curve "github.com/consensys/gnark-crypto/ecc/secp384r1"
	"github.com/consensys/gnark-crypto/ecc/secp384r1/fr"
	"github.com/consensys/gnark-crypto/signature"
)

// PublicKey holds the verification point.
type PublicKey struct{ A curve.G1Affine }

// PrivateKey holds the signing scalar and associated public key.
type PrivateKey struct {
	scalar fr.Element
	public PublicKey
}

// Signature stores both integers in canonical big-endian form.
type Signature struct{ R, S [fr.Bytes]byte }

var order = fr.Modulus()
var errEmptyDigest = errors.New("empty P-384 ECDSA digest")
var errInvalid = errors.New("invalid P-384 ECDSA encoding")

// GenerateKey samples a uniform nonzero scalar by rejection.
func GenerateKey(random io.Reader) (*PrivateKey, error) {
	var key PrivateKey
	k, err := sample(random, &key.scalar)
	if err != nil {
		return nil, err
	}
	key.public.A.ScalarMultiplicationBaseBytes(&k)
	return &key, nil
}

func sample(random io.Reader, scalar *fr.Element) ([48]byte, error) {
	var k [48]byte
	for {
		if _, err := io.ReadFull(random, k[:]); err != nil {
			return [48]byte{}, err
		}
		if scalar.SetBytes48(&k) && !scalar.IsZero() {
			return k, nil
		}
	}
}

func (p *PrivateKey) Public() signature.PublicKey {
	q := p.public
	return &q
}

func (p *PublicKey) Bytes() []byte { return p.A.Marshal() }

func (p *PublicKey) IsValid() bool { return !p.A.IsInfinity() && p.A.IsOnCurve() }

func (p *PublicKey) Equal(other signature.PublicKey) bool {
	q, ok := other.(*PublicKey)
	return ok && q != nil && p.A.Equal(&q.A)
}

func (p *PublicKey) SetBytes(buf []byte) (int, error) {
	var q PublicKey
	n, err := q.A.SetBytes(buf)
	if err != nil {
		return 0, err
	}
	if !q.IsValid() {
		return 0, errInvalid
	}
	*p = q
	return n, nil
}

func (p *PrivateKey) Bytes() []byte {
	if p.scalar.IsZero() {
		return nil
	}
	d := p.scalar.Bytes()
	return append(p.public.Bytes(), d[:]...)
}

// SetBytes reads x || y || d and checks that the public point matches d.
func (p *PrivateKey) SetBytes(buf []byte) (int, error) {
	const n = 3 * fr.Bytes
	if len(buf) < n {
		return 0, io.ErrShortBuffer
	}
	d := (*[48]byte)(buf[2*fr.Bytes : n])
	var q PrivateKey
	if !q.scalar.SetBytes48(d) || q.scalar.IsZero() {
		return 0, errInvalid
	}
	q.public.A.ScalarMultiplicationBaseBytes(d)
	if !bytes.Equal(q.public.Bytes(), buf[:2*fr.Bytes]) {
		return 0, errInvalid
	}
	*p = q
	return n, nil
}

func digest(msg []byte, h hash.Hash) []byte {
	if h == nil {
		return msg
	}
	h.Reset()
	h.Write(msg)
	return h.Sum(nil)
}

func (s *Signature) Bytes() []byte {
	var out [2 * fr.Bytes]byte
	copy(out[:], s.R[:])
	copy(out[fr.Bytes:], s.S[:])
	return out[:]
}

func (s *Signature) SetBytes(buf []byte) (int, error) {
	if len(buf) != 2*fr.Bytes {
		return 0, errInvalid
	}
	var q Signature
	copy(q.R[:], buf[:fr.Bytes])
	copy(q.S[:], buf[fr.Bytes:])
	var a, b fr.Element
	if a.SetBytesCanonical(q.R[:]) != nil || b.SetBytesCanonical(q.S[:]) != nil || a.IsZero() || b.IsZero() {
		return 0, errInvalid
	}
	*s = q
	return len(buf), nil
}

// Sign signs a digest or hashes the message with h before signing.
func (p *PrivateKey) Sign(msg []byte, h hash.Hash) ([]byte, error) {
	if p.scalar.IsZero() {
		return nil, errInvalid
	}
	d := digest(msg, h)
	if len(d) == 0 {
		return nil, errEmptyDigest
	}
	d = d[:min(len(d), fr.Bytes)]
	var buf [fr.Bytes]byte
	copy(buf[len(buf)-len(d):], d)
	var m fr.Element
	m.SetBytes48(&buf)
	for {
		var k, r, s, inv fr.Element
		kb, err := sample(rand.Reader, &k)
		if err != nil {
			return nil, err
		}
		var q curve.G1Affine
		q.ScalarMultiplicationBaseBytes(&kb)
		x := q.X.Bytes()
		r.SetBytes48(&x)
		if r.IsZero() {
			continue
		}
		// n-2 = 4*((n-3)/4)+1. The addition chain has a fixed schedule.
		inv.ExpBySqrtPm3o4(k).Square(&inv).Square(&inv).Mul(&inv, &k)
		s.Mul(&r, &p.scalar).Add(&s, &m).Mul(&s, &inv)
		if s.IsZero() {
			continue
		}
		sig := Signature{R: r.Bytes(), S: s.Bytes()}
		return sig.Bytes(), nil
	}
}

// Verify checks a fixed-width signature against the message or a precomputed digest.
func (p *PublicKey) Verify(sig, msg []byte, h hash.Hash) (bool, error) {
	if !p.IsValid() {
		return false, errInvalid
	}
	var parsed Signature
	if _, err := parsed.SetBytes(sig); err != nil {
		return false, err
	}
	d := digest(msg, h)
	if len(d) == 0 {
		return false, errEmptyDigest
	}
	m := new(big.Int).SetBytes(d[:min(len(d), fr.Bytes)])
	r := new(big.Int).SetBytes(parsed.R[:])
	s := new(big.Int).SetBytes(parsed.S[:])
	inv := new(big.Int).ModInverse(s, order)
	var u, v big.Int
	u.Mul(m, inv).Mod(&u, order)
	v.Mul(r, inv).Mod(&v, order)
	var sum curve.G1Jac
	sum.JointScalarMultiplicationBase(&p.A, &u, &v)
	if sum.Z.IsZero() {
		return false, nil
	}
	var a curve.G1Affine
	a.FromJacobian(&sum)
	a.X.BigInt(&v)
	return v.Mod(&v, order).Cmp(r) == 0, nil
}
