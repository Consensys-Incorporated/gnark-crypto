package swiftec_test

import (
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp256k1/fp"
	"github.com/consensys/gnark-crypto/internal/swiftec"
)

func TestDecodePolesAndSign(t *testing.T) {
	var zero, lambda fp.Element
	one := fp.NewElement(1)
	b := fp.NewElement(7)
	lambda.SetInt64(-3)
	lambda.Sqrt(&lambda)
	for _, inputs := range [][2]fp.Element{{zero, one}, {one, zero}} {
		_, _, finite := swiftec.Decode(&inputs[0], &inputs[1], &zero, &b, &lambda, nil, false)
		if finite {
			t.Fatal("expected the identity at a pole")
		}
	}
	x, y, ok := swiftec.Decode(&one, &one, &zero, &b, &lambda, nil, false)
	xNeg, yNeg, okNeg := swiftec.Decode(&one, &one, &zero, &b, &lambda, nil, true)
	if !ok || !okNeg || !x.Equal(&xNeg) || y.LexicographicallyLargest() || !yNeg.LexicographicallyLargest() || !y.Neg(&y).Equal(&yNeg) {
		t.Fatal("sign bit must select the two opposite roots")
	}
}
