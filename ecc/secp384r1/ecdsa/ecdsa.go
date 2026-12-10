// Package ecdsa implements ECDSA over NIST P-384 with fixed-width r || s signatures.
package ecdsa

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"hash"
	"io"
	"math/big"

	curve "github.com/consensys/gnark-crypto/ecc/secp384r1"
	"github.com/consensys/gnark-crypto/ecc/secp384r1/fr"
	"github.com/consensys/gnark-crypto/signature"
)

type PublicKey struct{ A curve.G1Affine }
type PrivateKey struct {
	key    *ecdsa.PrivateKey
	public PublicKey
}
type Signature struct{ R, S [fr.Bytes]byte }

var order = fr.Modulus()
var errInvalid = errors.New("invalid P-384 ECDSA encoding")

// GenerateKey samples a uniform nonzero scalar by rejection.
func GenerateKey(random io.Reader) (*PrivateKey, error) {
	var scalar [fr.Bytes]byte
	for {
		if _, err := io.ReadFull(random, scalar[:]); err != nil {
			return nil, err
		}
		key, err := ecdsa.ParseRawPrivateKey(elliptic.P384(), scalar[:])
		if err != nil {
			continue
		}
		return fromStandard(key)
	}
}
func fromStandard(key *ecdsa.PrivateKey) (*PrivateKey, error) {
	buf, err := key.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	priv := &PrivateKey{key: key}
	if err := priv.public.A.SetSEC1(buf); err != nil {
		return nil, err
	}
	return priv, nil
}
func (p *PrivateKey) Public() signature.PublicKey { q := p.public; return &q }
func (p *PublicKey) Bytes() []byte                { return p.A.Marshal() }
func (p *PublicKey) IsValid() bool                { return !p.A.IsInfinity() && p.A.IsOnCurve() }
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
	if p.key == nil {
		return nil
	}
	d, err := p.key.Bytes()
	if err != nil {
		return nil
	}
	return append(p.public.Bytes(), d...)
}
func (p *PrivateKey) SetBytes(buf []byte) (int, error) {
	const n = 3 * fr.Bytes
	if len(buf) < n {
		return 0, io.ErrShortBuffer
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P384(), buf[2*fr.Bytes:n])
	if err != nil {
		return 0, err
	}
	q, err := fromStandard(key)
	if err != nil {
		return 0, err
	}
	if !bytes.Equal(q.public.Bytes(), buf[:2*fr.Bytes]) {
		return 0, errInvalid
	}
	*p = *q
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
	if p.key == nil {
		return nil, errInvalid
	}
	r, s, err := ecdsa.Sign(rand.Reader, p.key, digest(msg, h))
	if err != nil {
		return nil, err
	}
	var sig Signature
	r.FillBytes(sig.R[:])
	s.FillBytes(sig.S[:])
	return sig.Bytes(), nil
}
func (p *PublicKey) Verify(sig, msg []byte, h hash.Hash) (bool, error) {
	if !p.IsValid() {
		return false, errInvalid
	}
	var parsed Signature
	if _, err := parsed.SetBytes(sig); err != nil {
		return false, err
	}
	d := digest(msg, h)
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
