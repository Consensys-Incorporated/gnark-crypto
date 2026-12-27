// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

// Package residue evaluates quartic and octic power residue symbols in prime
// fields with Euclidean descents instead of exponentiations.
//
// For p ≡ 1 mod 4 the quartic symbol x^((p-1)/4) is an exponent of i; for
// p ≡ 1 mod 8 the octic symbol x^((p-1)/8) is an exponent of a primitive
// eighth root of unity. Both are recovered from the residue of x modulo a
// prime π of norm p in Z[i] or Z[ζ8] through the reciprocity laws of those
// rings: a binary GCD in Z[i] (quartic) and Joye's descent in Z[ζ8]
// (octic, https://marcjoye.github.io/papers/Joy22octic.pdf).
//
// The inputs are little-endian limb magnitudes of any representative of the
// residue class whose ratio to the field element is a fourth or eighth power,
// so Montgomery forms with R = 2^(64n) qualify unchanged. The per-field
// constants (the primary prime π and the rounded reciprocals used to lift the
// input into the ring) are produced by internal/generator/config.
//
// The routines are variable-time: they are meant for public inputs such as
// subgroup membership tests.
package residue
