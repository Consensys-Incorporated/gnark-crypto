package twistededwards

import (
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
)

func TestSwiftECConicPoles(t *testing.T) {
	var zero fr.Element
	one := fr.One()
	check := func(u, v *fr.Element) {
		t.Helper()
		p := swiftEdwards(u, v, false)
		if !p.IsZero() {
			t.Fatal("expected the Edwards identity at a pole")
		}
	}
	check(&zero, &one)
	check(&one, &zero)
	// Force gx=0 by choosing v²=-f(t).
	for i := uint64(1); i < 100; i++ {
		u := fr.NewElement(i)
		var ft, f, v fr.Element
		ft.Square(&u).Add(&ft, &swiftFourA).Div(&ft, &u).Mul(&ft, &swiftTScale)
		f.Square(&ft).Add(&f, &swiftA).Mul(&f, &ft).Add(&f, &swiftB).Neg(&f)
		if v.Sqrt(&f) != nil && !v.IsZero() {
			check(&u, &v)
			return
		}
	}
	t.Fatal("missing rational test pole")
}
