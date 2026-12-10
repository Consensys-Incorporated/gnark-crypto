package hash_to_curve

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	txttmpl "text/template"

	"github.com/consensys/bavard"
	"github.com/consensys/gnark-crypto/internal/generator/common"
	"github.com/consensys/gnark-crypto/internal/generator/config"
	"github.com/consensys/gnark-crypto/internal/generator/hash_to_curve/template"
)

func Generate(conf config.Curve, baseDir string, gen *common.Generator) error {
	packageName := strings.ReplaceAll(conf.Name, "-", "")
	htcPackageName := "hash_to_curve"

	htcGen := common.NewDefaultGenerator(template.FS)

	// hash To curve
	genHashToCurve := func(point *config.Point, suite config.HashSuite) error {
		if suite == nil { //Nothing to generate. Bypass
			return nil
		}

		err := os.MkdirAll(filepath.Join(baseDir, htcPackageName), 0755)
		if err != nil {
			return fmt.Errorf("failed to create directory %s: %w", filepath.Join(baseDir, "hash_to_curve"), err)
		}

		entries := []bavard.Entry{
			{File: filepath.Join(baseDir, fmt.Sprintf("hash_to_%s.go", point.PointName)), Templates: []string{"root.go.tmpl", "root_sswu.go.tmpl", "root_svdw.go.tmpl"}},
			{File: filepath.Join(baseDir, fmt.Sprintf("hash_to_%s_test.go", point.PointName)), Templates: []string{"tests/hash_to_curve.go.tmpl"}},
		}
		htcEntries := []bavard.Entry{
			{File: filepath.Join(baseDir, htcPackageName, fmt.Sprintf("%s.go", point.PointName)), Templates: []string{"pkg_root.go.tmpl", "pkg_sswu.go.tmpl"}},
		}

		hashConf := suite.GetInfo(conf.Fp, point, conf.Name)
		if hashConf.MappingAlgorithm == "SSWU" {
			htcEntries = append(htcEntries,
				bavard.Entry{File: filepath.Join(baseDir, htcPackageName, fmt.Sprintf("%s_test.go", point.PointName)), Templates: []string{"tests/pkg.go.tmpl"}},
			)
		}

		funcs := make(txttmpl.FuncMap)
		funcs["asElement"] = hashConf.Field.Base.WriteElement
		bavardOpts := []func(*bavard.Bavard) error{bavard.Funcs(funcs)}

		return errors.Join(
			htcGen.GenerateWithOptions(hashConf, packageName, "", "", bavardOpts, entries...),
			htcGen.GenerateWithOptions(hashConf, htcPackageName, "", "", bavardOpts, htcEntries...),
		)
	}

	if suite := conf.HashE1RFC9380; suite != nil {
		info := suite.GetInfo(conf.Fp, &conf.G1, conf.Name)
		info.RFC9380 = true
		helpers := filepath.Join(baseDir, "internal", "rfc9380")
		if err := os.MkdirAll(helpers, 0755); err != nil {
			return err
		}
		opts := []func(*bavard.Bavard) error{bavard.Funcs(txttmpl.FuncMap{"asElement": info.Field.Base.WriteElement})}
		if err := htcGen.GenerateWithOptions(info, "rfc9380", helpers, "", opts,
			bavard.Entry{File: "sswu.go", Templates: []string{"pkg_root.go.tmpl", "pkg_sswu.go.tmpl"}},
			bavard.Entry{File: "sswu_test.go", Templates: []string{"tests/pkg.go.tmpl"}}); err != nil {
			return err
		}
		if err := htcGen.GenerateWithOptions(info, packageName, baseDir, "", opts,
			bavard.Entry{File: "hash_to_g1_rfc9380.go", Templates: []string{"rfc9380.go.tmpl", "root_sswu.go.tmpl"}}); err != nil {
			return err
		}
	}

	return errors.Join(
		genHashToCurve(&conf.G1, conf.HashE1),
		genHashToCurve(&conf.G2, conf.HashE2),
	)
}
