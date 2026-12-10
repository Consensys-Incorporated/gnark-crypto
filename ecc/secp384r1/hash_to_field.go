// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package secp384r1

import (
	"errors"

	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
	"github.com/consensys/gnark-crypto/field/hash"
)

// hashToField uses 192 security bits and L=72 (RFC 9380 section 8.3).
func hashToField(msg, dst []byte, count int) ([]fp.Element, error) {
	if len(dst) == 0 {
		return nil, errors.New("empty P-384 domain separation tag")
	}
	const L = 72
	buf, err := hash.ExpandMsgXmdSHA384(msg, dst, count*L)
	if err != nil {
		return nil, err
	}
	u := make([]fp.Element, count)
	for i := range u {
		u[i].SetBytes(buf[i*L : (i+1)*L])
	}
	return u, nil
}
