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

// Derived with the authors' general decoder. The independent calculation applies
// the dual maps, converts to Edwards coordinates, then doubles on the target.
func TestEdwardsReferenceVectors(t *testing.T) {
	t.Run("bls12-377/twistededwards", func(t *testing.T) {
		p, err := bls12377twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "d877ff330be390912dd046d2d1e963cc11aeb7f8cf3135945cd609ee2e8a37f" || p.Y.Text(16) != "97df9725b9f5db2e0907a95a0d55eb3ba788af111bb80a0d81407d7e044bda2" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls12-381/bandersnatch", func(t *testing.T) {
		p, err := bls12381bandersnatch.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "549dc27b9d227503ae4dc2b07f8ded3c03d97ac5ecda9078de8cfd066f780a82" || p.Y.Text(16) != "5cfa6b0dcddff0418c1b8a3b9cfdbf3a541292b9f5a157014421815f1d6f3700" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls12-381/twistededwards", func(t *testing.T) {
		p, err := bls12381twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "6057e9ec261d54cc3c564d604a78f2d0dced2d1f275463808e56c116a42025bd" || p.Y.Text(16) != "50994a834909fdd87865eeac4d03b08604632b60e016f8980af0fb45c3037892" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls24-315/twistededwards", func(t *testing.T) {
		p, err := bls24315twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "c745f6884df8989d66e2b48841d6804227cf0ac3f97e6f935ca71d6aaea5004" || p.Y.Text(16) != "a2d2cefa1c977ff47119aad89a517693a8939ea1ab5031756217f54450e6f23" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bls24-317/twistededwards", func(t *testing.T) {
		p, err := bls24317twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "24d4d232dec61ee1120be7d807729c07d2e13dc2dfbc74d726bb7610033e1cae" || p.Y.Text(16) != "111f3c2793162a82479be9f8d4ce26c91b43864936e387483726f205022ee05f" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bn254/twistededwards", func(t *testing.T) {
		p, err := bn254twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "24526e4a9e4d46dafecb32b0e81847ee2dcd37e365adbacf779d061e60afcb4a" || p.Y.Text(16) != "304e4ce8c2c4392adcaf5d434d89796544bdb5e1ddf0a21f2ad4f34e315ea76e" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bw6-633/twistededwards", func(t *testing.T) {
		p, err := bw6633twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "24529417fdfa73c966829482d14daba19db6791ccdf91b2ea4c51277d7c681d52a225fe41cc3b7c" || p.Y.Text(16) != "e24f08d55d45f28bb9c756adbb90a0039f0ce0175330c914f02eba13cd7421b2d8f1ec105c5c61" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
	t.Run("bw6-761/twistededwards", func(t *testing.T) {
		p, err := bw6761twistededwards.HashToCurveSwiftEC([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "810613a46eaf839ce720a9e1ea2e81eb8548f3ab51d4023e64db3a057812b67423ca044338da4780f175bd0b430eb0" || p.Y.Text(16) != "130aa22953782cf93812670daf6f1f8dcad4aa8718a87103f6a0c98f0ba1dbc34d761da8d81e91c4055e19ccd35f885" {
			t.Fatal("unexpected Edwards coordinates", err)
		}
	})
}
