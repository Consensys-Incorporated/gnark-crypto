package secp256r1

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp256r1/fp"
	"github.com/consensys/gnark-crypto/ecc/secp256r1/internal/rfc9380"
)

func TestRFC9380(t *testing.T) {
	// Appendix J.1, including hash_to_field and the individual mapped points.
	var suites []struct {
		DST   string
		Cases []struct {
			Msg string
			U   []string
			Q   [][2]string
			P   [2]string
		}
	}
	data, err := os.ReadFile("testdata/rfc9380.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &suites); err != nil {
		t.Fatal(err)
	}
	if len(suites) != 2 {
		t.Fatal("expected RO and NU suites")
	}
	for i, suite := range suites {
		hash := HashToG1RFC9380
		if i == 1 {
			hash = EncodeToG1RFC9380
		}
		t.Run(suite.DST, func(t *testing.T) {
			if len(suite.Cases) != 5 {
				t.Fatal("expected five vectors")
			}
			for _, v := range suite.Cases {
				msg, dst := []byte(v.Msg), []byte(suite.DST)
				u, err := fp.Hash(msg, dst, len(v.U))
				if err != nil {
					t.Fatal(err)
				}
				for j := range u {
					checkRFCField(t, &u[j], v.U[j])
					q := mapToCurveRFC9380(&u[j])
					checkRFCField(t, &q.X, v.Q[j][0])
					checkRFCField(t, &q.Y, v.Q[j][1])
				}
				p, err := hash(msg, dst)
				if err != nil {
					t.Fatal(err)
				}
				if !p.IsOnCurve() || !p.IsInSubGroup() {
					t.Fatalf("invalid group element for message %q", v.Msg)
				}
				checkRFCField(t, &p.X, v.P[0])
				checkRFCField(t, &p.Y, v.P[1])
			}
			if _, err := hash(nil, nil); err == nil {
				t.Fatal("accepted nil DST")
			}
			for _, length := range []int{0, 1, 255, 256} {
				_, err := hash(nil, make([]byte, length))
				if (err != nil) != (length == 0 || length > 255) {
					t.Errorf("DST length %d: %v", length, err)
				}
			}
		})
	}
}

func TestRFC9380ExceptionalInputs(t *testing.T) {
	// RFC 9380 §6.6.2 selects x = B/(Z*A) when Z*u² is 0 or -1.
	a, b := rfc9380.G1SSWUIsogenyCurveCoefficients()
	z := rfc9380.G1SSWUIsogenyZ()
	var wantX, root, negRoot fp.Element
	wantX.Mul(&z, &a).Div(&b, &wantX)
	root.Inverse(&z).Neg(&root)
	if root.Sqrt(&root) == nil {
		t.Fatal("expected -1/Z to have a square root")
	}
	negRoot.Neg(&root)

	for _, u := range []fp.Element{{}, root, negRoot} {
		p := mapToCurveRFC9380(&u)
		if !p.X.Equal(&wantX) || rfc9380.G1Sgn0(&p.Y) != rfc9380.G1Sgn0(&u) {
			t.Fatalf("incorrect exceptional SSWU output for u = %s", u.String())
		}
		if p.IsInfinity() || !p.IsOnCurve() || !p.IsInSubGroup() {
			t.Fatalf("invalid point for u = %s", u.String())
		}
	}
}

func checkRFCField(t *testing.T, got *fp.Element, want string) {
	t.Helper()
	b := got.Bytes()
	if s := hex.EncodeToString(b[:]); s != want {
		t.Fatalf("field element %s, want %s", s, want)
	}
}

func TestLegacySVDWOutputs(t *testing.T) {
	for _, tc := range []struct {
		f    func([]byte, []byte) (G1Affine, error)
		want string
	}{{HashToG1, "c94cdffc1e18f444bba553123550853b81bcbdb880de40a5d589abc0e7c79cb56881cd9a2c62bf5fb3f9dfe0597d82e4163805e264ba14aafe81eb05a22fe7d1"}, {EncodeToG1, "f32783c4e27305abd5789319af136ba38df0f08a8c22ec97160790dd64b451c32dd0b72ffd63ed0f23cc4f958fc535f4831465be989ac97057febf877d1b878e"}} {
		p, err := tc.f([]byte("abc"), []byte("legacy SVDW test"))
		if err != nil {
			t.Fatal(err)
		}
		b := p.Bytes()
		if hex.EncodeToString(b[:]) != tc.want {
			t.Fatal("legacy SVDW output changed")
		}
	}
}
