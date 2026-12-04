// Package hash2curve contains shared helpers for the experimental XMD suites.
package hash2curve

import (
	"crypto/sha256"
	"errors"
)

// DomainTag binds a suite prefix (including its separator) to the application
// tag. RFC 9380 section 5.3.3 reduces an oversize combined tag with SHA-256.
func DomainTag(prefix string, dst []byte) ([]byte, error) {
	if len(dst) == 0 {
		return nil, errors.New("empty hash-to-curve domain separation tag")
	}
	tag := append([]byte(prefix), dst...)
	if len(tag) > 255 {
		digest := sha256.Sum256(append([]byte("H2C-OVERSIZE-DST-"), tag...))
		return digest[:], nil
	}
	return tag, nil
}
