// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

//go:build purego || (!arm64 && !amd64)

package secp256r1

import "crypto/subtle"

// p256SelectGenerator scans every point in the row for a scalar-independent
// memory access pattern. index is in [0, 31].
func p256SelectGenerator(out *G1Affine, row *p256GeneratorRow, index int) {
	var q G1Affine
	for i := range row {
		mask := -uint64(subtle.ConstantTimeByteEq(byte(i), byte(index)))
		for j := range q.X {
			q.X[j] |= row[i].X[j] & mask
			q.Y[j] |= row[i].Y[j] & mask
		}
	}
	*out = q
}
