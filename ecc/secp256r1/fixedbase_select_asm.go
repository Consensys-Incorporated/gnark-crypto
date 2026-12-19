// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

//go:build (amd64 || arm64) && !purego

package secp256r1

// p256SelectGenerator scans all 32 points, selecting the zero-based index.
//
//go:noescape
func p256SelectGenerator(out *G1Affine, row *p256GeneratorRow, index int)
