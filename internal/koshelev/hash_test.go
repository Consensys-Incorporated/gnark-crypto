package koshelev_test

import (
	"bytes"
	"testing"

	b12 "github.com/consensys/gnark-crypto/ecc/bls12-377"
	b24 "github.com/consensys/gnark-crypto/ecc/bls24-315"
)

func testGroup[T comparable, P interface {
	*T
	IsOnCurve() bool
	IsInSubGroup() bool
	IsInfinity() bool
}](t *testing.T, f func([]byte, []byte) (T, error)) {
	t.Helper()
	if _, err := f(nil, nil); err == nil {
		t.Fatal("empty domain accepted")
	}
	for i := range 96 {
		msg := []byte{byte(i)}
		tag := []byte("reference")
		p, err := f(msg, tag)
		if err != nil || P(&p).IsInfinity() || !P(&p).IsOnCurve() || !P(&p).IsInSubGroup() {
			t.Fatalf("invalid output on input %d: %v", i, err)
		}
		if i == 0 {
			q, err := f(msg, tag)
			if err != nil || q != p {
				t.Fatal("nondeterministic hash")
			}
			q, err = f(msg, bytes.Repeat([]byte("x"), 300))
			if err != nil || q == p {
				t.Fatal("domain separation failed")
			}
		}
	}
}
func TestG1(t *testing.T) {
	t.Run("bls12-377", func(t *testing.T) { testGroup(t, b12.HashToG1Koshelev) })
	t.Run("bls24-315", func(t *testing.T) { testGroup(t, b24.HashToG1Koshelev) })
}

func compare[T any](b *testing.B, group string, swift, kosh func([]byte, []byte) (T, error)) {
	var msgs [64][1]byte
	for i := range msgs {
		msgs[i][0] = byte(i)
	}
	dst := []byte("SwiftEC benchmark")
	for _, v := range []struct {
		name string
		hash func([]byte, []byte) (T, error)
	}{{"SwiftEC", swift}, {"Koshelev", kosh}} {
		b.Run(group+"/"+v.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := v.hash(msgs[i%64][:], dst); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func BenchmarkHash(b *testing.B) {
	compare(b, "bls12-377/G1", b12.HashToG1SwiftEC, b12.HashToG1Koshelev)
	compare(b, "bls24-315/G1", b24.HashToG1SwiftEC, b24.HashToG1Koshelev)
}

// Affine reference using the three homogeneous ordinates and crtRatio from ePrint 2021/301.
func TestReferenceVectors(t *testing.T) {
	t.Run("bls12-377", func(t *testing.T) {
		p, err := b12.HashToG1Koshelev([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "3595914216555e8a926b0109380b71a7d2c0c2df50d0494cc8d8ae807f7048f99486300618f2849665c31561795de0" || p.Y.Text(16) != "56ad4f4a9188ff73ebd88acdd445ba9f47b8f69e79f23a93de20c2ebb45edb5f3762db486c9f226a9f0fecb2469e62" {
			t.Fatal("unexpected reference point", p, err)
		}
	})
	t.Run("bls24-315", func(t *testing.T) {
		p, err := b24.HashToG1Koshelev([]byte("abc"), []byte("reference"))
		if err != nil || p.X.Text(16) != "3943faa2796911f27b84411ab48adf52631596e130676b1a49d0df59465f6184f578ade1cbd3b3a" || p.Y.Text(16) != "338691ad440ceb364026e46ee2c4d319edf36341ea0a126295c1dd7f9fae9ed8578c9a3bf054a2b" {
			t.Fatal("unexpected reference point", p, err)
		}
	})
}
