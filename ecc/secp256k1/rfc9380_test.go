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
				checkRFCField(t, &p.X, v.P[0])
				checkRFCField(t, &p.Y, v.P[1])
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
