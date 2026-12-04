package twistededwards

import (
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
)

func TestElligator2RationalMapPoles(t *testing.T) {
	var zero, minusInvK fr.Element
	minusInvK.Inverse(&ell2K).Neg(&minusInvK)
	one := fr.One()
	for _, xy := range [][2]fr.Element{{zero, zero}, {minusInvK, one}} {
		p := ell2Edwards(&xy[0], &xy[1])
		if !p.IsZero() || p.Z.IsZero() {
			t.Fatal("expected a projective identity with nonzero Z")
		}
	}
}
