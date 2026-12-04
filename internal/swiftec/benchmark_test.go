package swiftec_test

import (
	"testing"

	bls12381 "github.com/consensys/gnark-crypto/ecc/bls12-381"
	"github.com/consensys/gnark-crypto/ecc/bn254"
	"github.com/consensys/gnark-crypto/ecc/secp256k1"
	"github.com/consensys/gnark-crypto/ecc/secp256r1"
)

func BenchmarkHash(b *testing.B) {
	compare(b, "bls12-381/G1", bls12381.HashToG1, bls12381.HashToG1SwiftEC)
	compare(b, "bls12-381/G2", bls12381.HashToG2, bls12381.HashToG2SwiftEC)
	compare(b, "bn254/G1", bn254.HashToG1, bn254.HashToG1SwiftEC)
	compare(b, "secp256k1/G1", secp256k1.HashToG1, secp256k1.HashToG1SwiftEC)
	compare(b, "secp256r1/G1", secp256r1.HashToG1, secp256r1.HashToG1SwiftEC)
}

func compare[T any](b *testing.B, name string, existing, swift func([]byte, []byte) (T, error)) {
	compareNamed(b, name, "existing", existing, swift)
}

func compareNamed[T any](b *testing.B, name, baselineName string, existing, swift func([]byte, []byte) (T, error)) {
	var messages [64][1]byte
	for i := range messages {
		messages[i][0] = byte(i)
	}
	dst := []byte("SwiftEC benchmark")
	for _, alg := range []struct {
		name string
		hash func([]byte, []byte) (T, error)
	}{{baselineName, existing}, {"SwiftEC", swift}} {
		b.Run(name+"/"+alg.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := alg.hash(messages[i%len(messages)][:], dst); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
