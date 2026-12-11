package swiftec_test

import (
	"bytes"
	"testing"

	bls12377 "github.com/consensys/gnark-crypto/ecc/bls12-377"
	bls12381 "github.com/consensys/gnark-crypto/ecc/bls12-381"
	bls24315 "github.com/consensys/gnark-crypto/ecc/bls24-315"
	bls24317 "github.com/consensys/gnark-crypto/ecc/bls24-317"
	"github.com/consensys/gnark-crypto/ecc/bn254"
	bw6633 "github.com/consensys/gnark-crypto/ecc/bw6-633"
	bw6761 "github.com/consensys/gnark-crypto/ecc/bw6-761"
	"github.com/consensys/gnark-crypto/ecc/grumpkin"
	"github.com/consensys/gnark-crypto/ecc/secp256k1"
	"github.com/consensys/gnark-crypto/ecc/secp256r1"
)

func TestSwiftECSuites(t *testing.T) {
	checkSuite(t, "ecc/bls12-377/G1", bls12377.HashToG1SwiftEC, (*bls12377.G1Affine).IsInfinity)
	checkSuite(t, "ecc/bls12-377/G2", bls12377.HashToG2SwiftEC, (*bls12377.G2Affine).IsInfinity)
	checkSuite(t, "ecc/bls12-381/G1", bls12381.HashToG1SwiftEC, (*bls12381.G1Affine).IsInfinity)
	checkSuite(t, "ecc/bls12-381/G2", bls12381.HashToG2SwiftEC, (*bls12381.G2Affine).IsInfinity)
	checkSuite(t, "ecc/bls24-315/G1", bls24315.HashToG1SwiftEC, (*bls24315.G1Affine).IsInfinity)
	checkSuite(t, "ecc/bls24-315/G2", bls24315.HashToG2SwiftEC, (*bls24315.G2Affine).IsInfinity)
	checkSuite(t, "ecc/bls24-317/G1", bls24317.HashToG1SwiftEC, (*bls24317.G1Affine).IsInfinity)
	checkSuite(t, "ecc/bls24-317/G2", bls24317.HashToG2SwiftEC, (*bls24317.G2Affine).IsInfinity)
	checkSuite(t, "ecc/bn254/G1", bn254.HashToG1SwiftEC, (*bn254.G1Affine).IsInfinity)
	checkSuite(t, "ecc/bn254/G2", bn254.HashToG2SwiftEC, (*bn254.G2Affine).IsInfinity)
	checkSuite(t, "ecc/bw6-633/G1", bw6633.HashToG1SwiftEC, (*bw6633.G1Affine).IsInfinity)
	checkSuite(t, "ecc/bw6-633/G2", bw6633.HashToG2SwiftEC, (*bw6633.G2Affine).IsInfinity)
	checkSuite(t, "ecc/bw6-761/G1", bw6761.HashToG1SwiftEC, (*bw6761.G1Affine).IsInfinity)
	checkSuite(t, "ecc/bw6-761/G2", bw6761.HashToG2SwiftEC, (*bw6761.G2Affine).IsInfinity)
	checkSuite(t, "ecc/grumpkin/G1", grumpkin.HashToG1SwiftEC, (*grumpkin.G1Affine).IsInfinity)
	checkSuite(t, "ecc/secp256k1/G1", secp256k1.HashToG1SwiftEC, (*secp256k1.G1Affine).IsInfinity)
	checkSuite(t, "ecc/secp256r1/G1", secp256r1.HashToG1SwiftEC, (*secp256r1.G1Affine).IsInfinity)
}

func checkSuite[T comparable, P interface {
	*T
	IsInSubGroup() bool
	IsOnCurve() bool
}](t *testing.T, name string, hash func([]byte, []byte) (T, error), neutral func(P) bool) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		if _, err := hash(nil, nil); err == nil {
			t.Fatal("accepted empty DST")
		}
		for i := range 48 {
			msg := []byte{byte(i)}
			if i == 0 {
				msg = nil
			}
			dst := []byte("SwiftEC test")
			if i == 1 {
				dst = bytes.Repeat([]byte("x"), 300)
			}
			p, err := hash(msg, dst)
			if err != nil || !P(&p).IsOnCurve() || !P(&p).IsInSubGroup() || neutral(&p) {
				t.Fatalf("input %x: invalid point or error %v", msg, err)
			}
			if i == 0 {
				again, err := hash(msg, dst)
				if err != nil || again != p {
					t.Fatal("non-deterministic hash")
				}
				diffMsg, err := hash([]byte("different message"), dst)
				if err != nil || diffMsg == p {
					t.Fatalf("output did not vary with message (err %v)", err)
				}
				other, err := hash(msg, []byte("other suite user"))
				if err != nil || other == p {
					t.Fatal("missing domain separation")
				}
			}
		}
	})
}
