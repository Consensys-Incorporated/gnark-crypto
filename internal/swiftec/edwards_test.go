package swiftec_test

import (
	"testing"

	bls12377twistededwards "github.com/consensys/gnark-crypto/ecc/bls12-377/twistededwards"
	bls12381bandersnatch "github.com/consensys/gnark-crypto/ecc/bls12-381/bandersnatch"
	bls12381twistededwards "github.com/consensys/gnark-crypto/ecc/bls12-381/twistededwards"
	bls24315twistededwards "github.com/consensys/gnark-crypto/ecc/bls24-315/twistededwards"
	bls24317twistededwards "github.com/consensys/gnark-crypto/ecc/bls24-317/twistededwards"
	bn254twistededwards "github.com/consensys/gnark-crypto/ecc/bn254/twistededwards"
	bw6633twistededwards "github.com/consensys/gnark-crypto/ecc/bw6-633/twistededwards"
	bw6761twistededwards "github.com/consensys/gnark-crypto/ecc/bw6-761/twistededwards"
)

// From params/koshelev_vectors.py, using affine conic formulas and Edwards doubling.
func TestEdwardsReferenceVectors(t *testing.T) {
	t.Run("bls12-377/twistededwards", func(t *testing.T) {
		p, err := bls12377twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "923db0cbc99d5b27881608e3832c464a50f9777128580c1461954374e5c4227" || p.Y.Text(16) != "f0bcef44ea4c68589a7969cf272fa5898801a6517d69ef05cf11f561ef55cde" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls12-381/bandersnatch", func(t *testing.T) {
		p, err := bls12381bandersnatch.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "340667765a20ebf2a4ff7cb3c34b1cbd9b05d4a9f2733a0e27ff19e25991eac" || p.Y.Text(16) != "164aa5dba01af8186a6965a04bca970c7b7e995b8d49f1d0f95b1b4547133831" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls12-381/twistededwards", func(t *testing.T) {
		p, err := bls12381twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "644a6adc7b16b451a6bf16479ca8b067f50670e5d6f1cbe1daf9eab40c6a206d" || p.Y.Text(16) != "503e74df3ac42e9e4d458f033ca41df55689b45fe5881f08ba62c7d5c5f3447d" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls24-315/twistededwards", func(t *testing.T) {
		p, err := bls24315twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "cbaf49ef0bbe0cb2da93c1367ae5158dbfaaaef1602b2d5936167efe2f337de" || p.Y.Text(16) != "283cb12f02f082186335d2f73c3b9df3b50f325987c5097521e2df7aed32088" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls24-317/twistededwards", func(t *testing.T) {
		p, err := bls24317twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "2127fdce033a2aa309d72da295f0b9c315d76a0053e23c8e129715a8d3d8d343" || p.Y.Text(16) != "10077719c5b078a5eb9d0e5802199cfefef95eeccea11fbcbfd905dfc2d12f17" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bn254/twistededwards", func(t *testing.T) {
		p, err := bn254twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "1b68e175d6ed1b64e943eb3a63c77f01db0548d2c5a1fb68bd12ec86f2b0b5f7" || p.Y.Text(16) != "784fc9bd3f34a224fbee0794f002948e8b709fc63f22bedbf111832a4b3930b" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bw6-633/twistededwards", func(t *testing.T) {
		p, err := bw6633twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "946d699c91f35c35f7c6915fb89a2768908e68671ed18a531399736c18ba4d1262285f89f68c4d" || p.Y.Text(16) != "3edaa55653a2c7e3b691d8610e422bd8dc82aa4ca4e6dbd5e9dcbb4e6663af9c4261d3365b852ba" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bw6-761/twistededwards", func(t *testing.T) {
		p, err := bw6761twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "1a03ca374072a4773a4a4ba1f3c37a567a9c4a4665e395e644126c273f9b20c8a5703b3a567a71d6ca5e38a9ade0a8a" || p.Y.Text(16) != "1a8613cabbdc2302fc062c5647034f05badc6b7f5ece84ac3df4c0689aab3ac522812597ebff95fc66502025ec92503" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
}
