// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"errors"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
)

// MarshalSEC1 returns the SEC 1 encoding, including 0x00 for infinity.
func (p *G1Affine) MarshalSEC1(compressed bool) []byte {
	if p.IsInfinity() {
		return []byte{0}
	}
	if compressed {
		var buf [1 + fp.Bytes]byte
		buf[0] = 2 | byte(p.Y.Bits()[0]&1)
		fp.BigEndian.PutElement((*[fp.Bytes]byte)(buf[1:]), p.X)
		return buf[:]
	}
	var buf [1 + 2*fp.Bytes]byte
	buf[0] = 4
	fp.BigEndian.PutElement((*[fp.Bytes]byte)(buf[1:]), p.X)
	fp.BigEndian.PutElement((*[fp.Bytes]byte)(buf[1+fp.Bytes:]), p.Y)
	return buf[:]
}

// SetSEC1 parses one canonical compressed or uncompressed SEC 1 point, or infinity.
func (p *G1Affine) SetSEC1(buf []byte) error {
	var q G1Affine
	switch {
	case len(buf) == 1 && buf[0] == 0:
	case len(buf) == 1+2*fp.Bytes && buf[0] == 4:
		if _, err := q.SetBytes(buf[1:]); err != nil {
			return err
		}
		if q.IsInfinity() {
			return errors.New("invalid affine SEC 1 point")
		}
	case len(buf) == 1+fp.Bytes && (buf[0] == 2 || buf[0] == 3):
		if err := q.X.SetBytesCanonical(buf[1:]); err != nil {
			return err
		}
		var rhs fp.Element
		rhs.Square(&q.X).Add(&rhs, &aCurveCoeff).Mul(&rhs, &q.X).Add(&rhs, &bCurveCoeff)
		if q.Y.Sqrt(&rhs) == nil {
			return errors.New("invalid compressed P-384 point")
		}
		if byte(q.Y.Bits()[0]&1) != buf[0]&1 {
			q.Y.Neg(&q.Y)
		}
	default:
		return errors.New("invalid SEC 1 encoding")
	}
	*p = q
	return nil
}
