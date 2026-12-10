// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

// Package secp384r1 implements NIST P-384 (secp384r1).
//
// HashToG1 and EncodeToG1 implement the SHA-384 suites in RFC 9380 §8.3.
// MarshalSEC1 and SetSEC1 implement the SEC 1 wire format. The fixed-width
// Bytes and SetBytes methods use 96-byte x || y and encode infinity as zeros.
// Use the fixed-width scalar byte methods for secret scalar multiplication.
// The big.Int interfaces and multi-scalar multiplication process public inputs.
package secp384r1

import (
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
)

// ID identifies NIST P-384 in the ecc package.
const ID = ecc.SECP384R1

// Coefficients of y² = x³ + ax + b.
var aCurveCoeff fp.Element
var bCurveCoeff fp.Element

// generator of the r-torsion group
var g1Gen G1Jac

var g1GenAff G1Affine

// point at infinity
var g1Infinity G1Jac

func init() {
	aCurveCoeff.SetInt64(-3)
	bCurveCoeff.SetString("27580193559959705877849011840389048093056905856361568521428707301988689241309860865136260764883745107765439761230575")

	g1Gen.X.SetString("26247035095799689268623156744566981891852923491109213387815615900925518854738050089022388053975719786650872476732087")
	g1Gen.Y.SetString("8325710961489029985546751289520108179287853048861315594709205902480503199884419224438643760392947333078086511627871")
	g1Gen.Z.SetOne()

	g1GenAff.FromJacobian(&g1Gen)

	// (X,Y,Z) = (1,1,0)
	g1Infinity.X.SetOne()
	g1Infinity.Y.SetOne()
}

// Generators returns the standard generator in Jacobian and affine coordinates.
func Generators() (g1Jac G1Jac, g1Aff G1Affine) {
	g1Aff = g1GenAff
	g1Jac = g1Gen
	return
}

// CurveCoefficients returns the a, b coefficients of the curve equation.
func CurveCoefficients() (a, b fp.Element) {
	return aCurveCoeff, bCurveCoeff
}
