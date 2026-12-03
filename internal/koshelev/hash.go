// Package koshelev implements the published square-b, j=0 construction of
// ePrint 2021/301. These experimental variable-time suites are for public data.
//
//go:generate python3 params/generate.py
package koshelev

import (
	"crypto/sha256"
	"errors"
)

// DomainTag combines a suite identifier with its application domain.
func DomainTag(suite string, dst []byte) ([]byte, error) {
	if len(dst) == 0 {
		return nil, errors.New("Koshelev requires a nonempty domain separation tag")
	}
	tag := append([]byte("gnark-crypto/Koshelev-H3-v1/"+suite+"/"), dst...)
	if len(tag) > 255 {
		d := sha256.Sum256(append([]byte("H2C-OVERSIZE-DST-"), tag...))
		return d[:], nil
	}
	return tag, nil
}
