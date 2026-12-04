package hash_to_curve

import (
	"fmt"
	"math/big"
	"path/filepath"
	"strings"

	"github.com/consensys/bavard"
	"github.com/consensys/gnark-crypto/internal/generator/common"
	"github.com/consensys/gnark-crypto/internal/generator/config"
	field "github.com/consensys/gnark-crypto/internal/generator/field/config"
	"github.com/consensys/gnark-crypto/internal/generator/hash_to_curve/template"
)

// GenerateSwiftEC emits the opt-in suites independently of the RFC map configuration.
func GenerateSwiftEC(c config.Curve, dir string) error {
	p := c.FpInfo.Modulus()
	root := new(big.Int).ModSqrt(big.NewInt(-3), p)
	// The base-field construction requires q = 1 mod 3.
	if root == nil {
		return nil
	}
	if other := new(big.Int).Sub(p, root); other.Cmp(root) < 0 {
		root = other
	}
	gen := common.NewDefaultGenerator(template.FS)
	points := []config.Point{c.G1}
	if c.HasG2() {
		points = append(points, c.G2)
	}
	for _, point := range points {
		data := struct {
			config.Point
			Curve, Group, Lambda    string
			Coefficients, P256Conic []string
		}{Point: point, Curve: c.Name, Group: strings.ToUpper(point.PointName), Lambda: c.Fp.WriteElement(field.Element{*root})}
		switch point.CoordExtDegree {
		case 1:
			data.Coefficients = []string{""}
		case 2:
			data.Coefficients = []string{".A0", ".A1"}
		case 4:
			data.Coefficients = []string{".B0.A0", ".B0.A1", ".B1.A0", ".B1.A1"}
		default:
			return fmt.Errorf("%s/%s: unsupported SwiftEC extension degree %d", c.Name, point.PointName, point.CoordExtDegree)
		}
		if !point.IsZeroA() && c.Name != "secp256r1" {
			return fmt.Errorf("%s/%s: missing SwiftEC conic parameters", c.Name, point.PointName)
		}
		if c.Name == "secp256r1" {
			// X0 (ascending powers), then Y0, from SwiftEC's reference parameters/P256.
			for _, decimal := range []string{
				"72402878073688514558696546499041629266237135073063586190556865101410190888094",
				"87259034199983582448131960955643677496937372051237793188553049556356375626956",
				"79590650173511991483349173699886758896967575878758521100255198758162002409904",
				"26895936680464261060020821327532362641796128279102205464958515732833961445805",
				"102868106456433133884483737613882731040771060075621085360470254629499268085043",
			} {
				n, ok := new(big.Int).SetString(decimal, 10)
				if !ok {
					panic("invalid P256 conic parameter")
				}
				data.P256Conic = append(data.P256Conic, c.Fp.WriteElement(field.Element{*n}))
			}
		}
		if err := gen.Generate(data, strings.ReplaceAll(c.Name, "-", ""), "", "", bavard.Entry{File: filepath.Join(dir, "swiftec_"+point.PointName+".go"), Templates: []string{"swiftec.go.tmpl"}}); err != nil {
			return err
		}
	}
	return nil
}
