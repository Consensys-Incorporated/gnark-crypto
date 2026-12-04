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

// RFC 9380 affine reference using separate cubic evaluations, then the dual
// maps on each point, followed by addition and doubling on the target curve.
func TestElligator2Vectors(t *testing.T) {
	t.Run("bls12-377/twistededwards", func(t *testing.T) {
		p, err := bls12377twistededwards.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "19b1444382f059a91383a47948630c011a2ad4c130de9f11967a25f528d1b0e" || p.Y.Text(16) != "c84a82cae31e19600d6669493ba7c69d020231503ed7c0b8b1c105cda9fc26c" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
	t.Run("bls12-381/bandersnatch", func(t *testing.T) {
		p, err := bls12381bandersnatch.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "b5a077c059bdd061dbc29a38f9506d04302ffb7dc4a734a7a91d0f0147c371c" || p.Y.Text(16) != "2f6b2d9d157e8dcbf337abd29b3d07c764838a431505a168ad7b5d0abaab7628" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
	t.Run("bls12-381/twistededwards", func(t *testing.T) {
		p, err := bls12381twistededwards.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "6a696b8b6d341f2377115449d30e3607501ce1c213bd59e05b155459f89bb978" || p.Y.Text(16) != "3dd9d8b954ee5e791d2ebc70ea1f521a51f95432b2533fcfe66b678bc6f9cc1e" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
	t.Run("bls24-315/twistededwards", func(t *testing.T) {
		p, err := bls24315twistededwards.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "b8d6ad7f6ba5c26f31afc64264fe2d56898a64a3d8e9c17bcf658e8e13eaa63" || p.Y.Text(16) != "1208161c58b396b3b870906eed7c0c8391b8c239536d14a0667c27969f27b382" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
	t.Run("bls24-317/twistededwards", func(t *testing.T) {
		p, err := bls24317twistededwards.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "13c6d82d74b6c7eb6fe3d7afdb17de2911bbd12d53b607c2f72f6f0a648a49" || p.Y.Text(16) != "18caae85baa08032d783c79ed6479c26dcce54e835f6f5a82e43a53c416ba852" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
	t.Run("bn254/twistededwards", func(t *testing.T) {
		p, err := bn254twistededwards.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "1cecd2a8b7bfee1a2ec931cb7c1d6dc012f2fdc0bdac0fc6956805d68108cfcd" || p.Y.Text(16) != "2362a24788e11c0ec79649cbd21744891b0f51de56164c159596c8a009a390dd" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
	t.Run("bw6-633/twistededwards", func(t *testing.T) {
		p, err := bw6633twistededwards.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "6a382a839bdce3683740c951958d9dbe27db188a991aab8cd71ef1043afc96c3916bc42e2f69aa" || p.Y.Text(16) != "3b3ba17fd6bf23921de3a2568bc4ab641723df9c2d33643195b5dae6b79b901146839433314a129" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
	t.Run("bw6-761/twistededwards", func(t *testing.T) {
		p, err := bw6761twistededwards.HashToCurveElligator2([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "1357d38d745b9ba4eb3f0a6c3e890c0cedc1017aa26955fedb9bc916144cf6501724023f90ac601342fa5460153aacb" || p.Y.Text(16) != "bc8f2aa0679928a26f9186d567d0d42f071b893122184b17d63d42e8244880e34a230030a6bffcbc18597336cee57" {
			t.Fatalf("unexpected coordinates: %v %v", p, err)
		}
	})
}

func TestElligator2Suites(t *testing.T) {
	checkSuite(t, "bls12-377/twistededwards", bls12377twistededwards.HashToCurveElligator2, (*bls12377twistededwards.PointAffine).IsZero)
	checkSuite(t, "bls12-381/bandersnatch", bls12381bandersnatch.HashToCurveElligator2, (*bls12381bandersnatch.PointAffine).IsZero)
	checkSuite(t, "bls12-381/twistededwards", bls12381twistededwards.HashToCurveElligator2, (*bls12381twistededwards.PointAffine).IsZero)
	checkSuite(t, "bls24-315/twistededwards", bls24315twistededwards.HashToCurveElligator2, (*bls24315twistededwards.PointAffine).IsZero)
	checkSuite(t, "bls24-317/twistededwards", bls24317twistededwards.HashToCurveElligator2, (*bls24317twistededwards.PointAffine).IsZero)
	checkSuite(t, "bn254/twistededwards", bn254twistededwards.HashToCurveElligator2, (*bn254twistededwards.PointAffine).IsZero)
	checkSuite(t, "bw6-633/twistededwards", bw6633twistededwards.HashToCurveElligator2, (*bw6633twistededwards.PointAffine).IsZero)
	checkSuite(t, "bw6-761/twistededwards", bw6761twistededwards.HashToCurveElligator2, (*bw6761twistededwards.PointAffine).IsZero)
}

func BenchmarkEdwardsHash(b *testing.B) {
	compareNamed(b, "bls12-377/twistededwards", "Elligator2", bls12377twistededwards.HashToCurveElligator2, bls12377twistededwards.HashToCurveSwiftEC)
	compareNamed(b, "bls12-381/bandersnatch", "Elligator2", bls12381bandersnatch.HashToCurveElligator2, bls12381bandersnatch.HashToCurveSwiftEC)
	compareNamed(b, "bls12-381/twistededwards", "Elligator2", bls12381twistededwards.HashToCurveElligator2, bls12381twistededwards.HashToCurveSwiftEC)
	compareNamed(b, "bls24-315/twistededwards", "Elligator2", bls24315twistededwards.HashToCurveElligator2, bls24315twistededwards.HashToCurveSwiftEC)
	compareNamed(b, "bls24-317/twistededwards", "Elligator2", bls24317twistededwards.HashToCurveElligator2, bls24317twistededwards.HashToCurveSwiftEC)
	compareNamed(b, "bn254/twistededwards", "Elligator2", bn254twistededwards.HashToCurveElligator2, bn254twistededwards.HashToCurveSwiftEC)
	compareNamed(b, "bw6-633/twistededwards", "Elligator2", bw6633twistededwards.HashToCurveElligator2, bw6633twistededwards.HashToCurveSwiftEC)
	compareNamed(b, "bw6-761/twistededwards", "Elligator2", bw6761twistededwards.HashToCurveElligator2, bw6761twistededwards.HashToCurveSwiftEC)
}
