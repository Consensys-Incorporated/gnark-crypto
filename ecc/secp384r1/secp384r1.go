// Copyright 2020-2025 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

// Package secp384r1 implements NIST P-384 (secp384r1).
package secp384r1

import (
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/secp384r1/fp"
)

// ID secp384r1 ID
const ID = ecc.SECP384R1

// aCurveCoeff is the a coefficients of the curve Y²=X³+ax+b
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

// Generators return the generators of the r-torsion group, resp. in ker(pi-id), ker(Tr)
func Generators() (g1Jac G1Jac, g1Aff G1Affine) {
	g1Aff = g1GenAff
	g1Jac = g1Gen
	return
}

// CurveCoefficients returns the a, b coefficients of the curve equation.
func CurveCoefficients() (a, b fp.Element) {
	return aCurveCoeff, bCurveCoeff
}
