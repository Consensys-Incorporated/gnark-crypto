package secp256k1

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp256k1/fp"
	"github.com/consensys/gnark-crypto/ecc/secp256k1/internal/rfc9380"
)

func TestRFC9380(t *testing.T) {
	// Appendix J.8, including hash_to_field and the individual mapped points.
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
					rfc9380.G1Isogeny(&q.X, &q.Y)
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
		rfc9380.G1Isogeny(&p.X, &p.Y)
		if p.IsInfinity() || !p.IsOnCurve() || !p.IsInSubGroup() {
			t.Fatalf("invalid point for u = %s", u.String())
		}
	}
}

func TestAddOnE1Prime(t *testing.T) {
	u := fp.NewElement(1)
	p := mapToCurveRFC9380(&u)
	u.Double(&u)
	q := mapToCurveRFC9380(&u)
	var neg, infinity G1Affine
	neg.Neg(&p)

	image := func(p G1Affine) G1Affine {
		if !p.IsInfinity() {
			rfc9380.G1Isogeny(&p.X, &p.Y)
		}
		return p
	}
	for _, pair := range [][2]G1Affine{
		{p, q}, {p, p}, {p, neg}, {p, infinity}, {infinity, p}, {infinity, infinity},
	} {
		got := image(addOnE1Prime(&pair[0], &pair[1]))
		x, y := image(pair[0]), image(pair[1])
		var want G1Affine
		want.Add(&x, &y)
		if !got.Equal(&want) {
			t.Fatalf("isogeny did not preserve sum of %v and %v", pair[0], pair[1])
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
	}{{HashToG1, "6589b5ffa47af53b51ed2a057ae592c15c3511dd8afad34eb014711dbed39b1defa4648bd26a8ff291db1463846d0cedd308f63fdde431621b81defed05d3f2e"}, {EncodeToG1, "cb021c34d348367fc8f0861f932532b8adc6efbede79002e0ed2100937ddf40fee19fa8776b201e98a69f7fb0b74acaf541ae3546806758da64447f16cc7b2e4"}} {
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
