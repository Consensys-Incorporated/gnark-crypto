// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package bls12381

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bls12-381/fp"
	"github.com/consensys/gnark-crypto/ecc/bls12-381/fr"
)

// Point order for PLONK: L, R, O, H0, H1, H2, Z, opening H, shifted opening H.
// Groth16 uses g1[0] for A, g1[1] for C, and g2 for B.
type snarkFixture struct {
	g1          [9]G1Affine
	g2          G2Affine
	evaluations [6]fr.Element
}

func newSnarkFixture(seed int) (f snarkFixture) {
	_, _, p, q := Generators()
	for i := range f.g1 {
		digest := sha256.Sum256([]byte(fmt.Sprintf("snark point %d/%d", seed, i)))
		f.g1[i].ScalarMultiplication(&p, new(big.Int).SetBytes(digest[:]))
	}
	digest := sha256.Sum256([]byte(fmt.Sprintf("snark twist %d", seed)))
	f.g2.ScalarMultiplication(&q, new(big.Int).SetBytes(digest[:]))
	for i := range f.evaluations {
		f.evaluations[i].SetUint64(uint64(1 + i + seed))
	}
	return
}

func checkSnarkBlock[P comparable](t *testing.T, points []P, negative P, native []byte,
	encode func([]P) []byte, decode func([]byte) ([]P, error)) {
	t.Helper()
	width := len(native) / len(points)
	check := func(in []P, escape bool) {
		t.Helper()
		wire := encode(in)
		if len(wire) != len(native) || (wire[0]&0x80 != 0) != escape {
			t.Fatal("unexpected block format")
		}
		got, err := decode(wire)
		if err != nil || !slices.Equal(in, got) {
			t.Fatal("round trip", err)
		}
	}
	check(points, false)
	for i := range points {
		in := slices.Clone(points)
		var infinity P
		in[i] = infinity
		check(in, true)
	}
	repeated := slices.Clone(points)
	repeated[1] = repeated[0]
	check(repeated, true)
	repeated[1] = negative
	check(repeated, true)

	wire := encode(points)
	reserved := slices.Clone(wire)
	reserved[0] |= 0x60
	invalidCoordinate := slices.Clone(wire)
	fp.Modulus().FillBytes(invalidCoordinate[width : width+fp.Bytes])
	for _, bad := range [][]byte{wire[:len(wire)-1], append(wire, 0), reserved, invalidCoordinate, native} {
		if _, err := decode(bad); err == nil {
			t.Fatal("accepted malformed or noncanonical block")
		}
	}
}

func TestSnarkFixedG1(t *testing.T) {
	_, _, base, _ := Generators()
	var points [3]G1Affine
	var native []byte
	for i := range points {
		points[i].ScalarMultiplication(&base, big.NewInt(int64(i+1)))
		w := points[i].Bytes()
		native = append(native, w[:]...)
	}
	var opposite G1Affine
	opposite.Neg(&points[0])

	t.Run("Double", func(t *testing.T) {
		checkSnarkBlock(t, points[:2], opposite, native[:2*SizeOfG1AffineCompressed],
			func(points []G1Affine) []byte { w := CompressDoubleG1((*[2]G1Affine)(points)); return w[:] },
			func(w []byte) ([]G1Affine, error) { p, err := DecompressDoubleG1(w); return p[:], err })
	})

	t.Run("Triple", func(t *testing.T) {
		checkSnarkBlock(t, points[:3], opposite, native[:3*SizeOfG1AffineCompressed],
			func(points []G1Affine) []byte { w := CompressTripleG1((*[3]G1Affine)(points)); return w[:] },
			func(w []byte) ([]G1Affine, error) { p, err := DecompressTripleG1(w); return p[:], err })
	})
}

func TestSnarkFixedG2(t *testing.T) {
	_, _, _, base := Generators()
	var points [3]G2Affine
	var native []byte
	for i := range points {
		points[i].ScalarMultiplication(&base, big.NewInt(int64(i+1)))
		w := points[i].Bytes()
		native = append(native, w[:]...)
	}
	var opposite G2Affine
	opposite.Neg(&points[0])

	t.Run("Double", func(t *testing.T) {
		checkSnarkBlock(t, points[:2], opposite, native[:2*SizeOfG2AffineCompressed],
			func(points []G2Affine) []byte { w := CompressDoubleG2((*[2]G2Affine)(points)); return w[:] },
			func(w []byte) ([]G2Affine, error) { p, err := DecompressDoubleG2(w); return p[:], err })
	})

	t.Run("Triple", func(t *testing.T) {
		checkSnarkBlock(t, points[:3], opposite, native[:3*SizeOfG2AffineCompressed],
			func(points []G2Affine) []byte { w := CompressTripleG2((*[3]G2Affine)(points)); return w[:] },
			func(w []byte) ([]G2Affine, error) { p, err := DecompressTripleG2(w); return p[:], err })
	})
}
func TestSnarkMixed(t *testing.T) {
	for seed := range 32 {
		f := newSnarkFixture(seed)
		for mask := range 4 {
			p, q := f.g1[0], f.g2
			if mask&1 != 0 {
				p.SetInfinity()
			}
			if mask&2 != 0 {
				q.SetInfinity()
			}
			w := CompressMixedG1G2(&p, &q)
			if (w[0]&0x80 != 0) != (mask != 0) {
				t.Fatal("unexpected chart", seed, mask)
			}
			a, b, e := DecompressMixedG1G2(w[:])
			if e != nil || a != p || b != q {
				t.Fatal(seed, mask, e)
			}
		}
	}
	f := newSnarkFixture(1)
	w := CompressMixedG1G2(&f.g1[0], &f.g2)
	checkBad := func(b []byte) {
		t.Helper()
		a, q, e := DecompressMixedG1G2(b)
		if e == nil || !a.IsInfinity() || !q.IsInfinity() {
			t.Fatal("accepted invalid block")
		}
	}
	checkBad(w[:len(w)-1])
	checkBad(append(w[:], 0))
	bad := w
	bad[0] |= 0x60
	checkBad(bad[:])
	bad = w
	clear(bad[fp.Bytes : 2*fp.Bytes])
	checkBad(bad[:])
	bad = w
	copy(bad[2*fp.Bytes:], fp.Modulus().FillBytes(make([]byte, fp.Bytes)))
	checkBad(bad[:])
	a, b := f.g1[0].Bytes(), f.g2.Bytes()
	copy(w[:], b[:])
	copy(w[2*fp.Bytes:], a[:])
	checkBad(w[:])
}

func TestSnarkRejectNonSubgroup(t *testing.T) {
	f := newSnarkFixture(1)
	// (0,2) is on E but outside G1. Exercise regular and exceptional encodings.
	torsion := G1Affine{Y: fp.NewElement(2)}
	if !torsion.IsOnCurve() || torsion.IsInSubGroup() {
		t.Fatal("bad torsion fixture")
	}
	for _, q := range []G2Affine{f.g2, {}} {
		w := CompressMixedG1G2(&torsion, &q)
		if _, _, err := DecompressMixedG1G2(w[:]); err == nil {
			t.Fatal("mixed accepted G1 torsion")
		}
	}
	// Construct a twist point before cofactor clearing to exercise the G2 check.
	var twist G2Affine
	for n := uint64(1); ; n++ {
		twist.X.A0.SetUint64(n)
		twist.X.A1.SetOne()
		rhs := twist.X
		rhs.Square(&twist.X).Mul(&rhs, &twist.X).Add(&rhs, &bTwistCurveCoeff)
		twist.Y.Sqrt(&rhs)
		if twist.IsOnCurve() && !twist.IsInSubGroup() {
			break
		}
	}
	w := CompressMixedG1G2(&f.g1[0], &twist)
	if _, _, err := DecompressMixedG1G2(w[:]); err == nil {
		t.Fatal("mixed accepted G2 outside subgroup")
	}
	for _, first := range []G1Affine{f.g1[0], {}} {
		pair := [2]G1Affine{first, torsion}
		w := CompressDoubleG1(&pair)
		if _, err := DecompressDoubleG1(w[:]); err == nil {
			t.Fatal("G1 double accepted torsion")
		}
		triple := [3]G1Affine{first, f.g1[1], torsion}
		wt := CompressTripleG1(&triple)
		if _, err := DecompressTripleG1(wt[:]); err == nil {
			t.Fatal("G1 triple accepted torsion")
		}
	}
	for _, first := range []G2Affine{f.g2, {}} {
		pair := [2]G2Affine{first, twist}
		w := CompressDoubleG2(&pair)
		if _, err := DecompressDoubleG2(w[:]); err == nil {
			t.Fatal("G2 double accepted non-subgroup input")
		}
		var second G2Affine
		second.Double(&f.g2)
		triple := [3]G2Affine{first, second, twist}
		wt := CompressTripleG2(&triple)
		if _, err := DecompressTripleG2(wt[:]); err == nil {
			t.Fatal("G2 triple accepted non-subgroup input")
		}
	}

}

// invertSnarkChart recovers the G2 ordinate, t = x0/x1 and g = x1^3.
// Leaving the cube root pending lets the mixed decoder combine it with G1.
func invertSnarkChart(q *G2Affine, z0, z1 *fp.Element) (t, g fp.Element, ok bool) {
	if z1.IsZero() {
		return
	}
	var den, a fp.Element
	one := fp.One()
	six := fp.NewElement(6)
	a.Square(z1).Mul(&a, &six)
	den.Add(z0, &a).Double(&den).Neg(&den)
	if den.IsZero() {
		return
	}
	t.Square(z0).Add(&t, a.Double(&a)).Sub(&t, &one).Div(&t, &den)
	var c subfieldChart
	c.evaluate(&t)
	if c.det.IsZero() || c.l.IsZero() {
		return
	}
	a.Mul(z1, &c.det).Inverse(&a).Mul(&a, &c.l)
	q.Y.A0.Mul(z0, &c.g1).Sub(&q.Y.A0, &c.f1).Mul(&q.Y.A0, &a)
	q.Y.A1.Mul(z0, &c.g0).Sub(&q.Y.A1, &c.f0).Neg(&q.Y.A1).Mul(&q.Y.A1, &a)
	g.Mul(&q.Y.A0, &q.Y.A1).Double(&g).Sub(&g, &bTwistCurveCoeff.A1).Div(&g, &c.alpha)
	return t, g, !g.IsZero()
}

// Compare the projective decoder with the original affine chart on arbitrary
// coordinates, including inputs that do not correspond to subgroup points.
func TestSnarkChartFractions(t *testing.T) {
	for i := range 512 {
		z0 := fp.NewElement(uint64(i*i + 5))
		z1 := fp.NewElement(uint64(i))
		if i == 1 {
			z0.SetInt64(-6)
		} // t has a zero denominator
		var ref G2Affine
		slope, g, ok := invertSnarkChart(&ref, &z0, &z1)
		c, got := decodeChartFractions(&z0, &z1)
		if got != ok {
			t.Fatalf("chart domain mismatch for input %d", i)
		}
		if !ok {
			continue
		}
		var a, b fp.Element
		if !a.Mul(&slope, &c.tDen).Equal(&c.tNum) ||
			!a.Mul(&g, &c.gDen).Equal(b.Square(&c.tDen).Mul(&b, &c.gNum)) ||
			!a.Mul(&ref.Y.A0, &c.gDen).Equal(b.Mul(&c.y0, &c.yFactor)) ||
			!a.Mul(&ref.Y.A1, &c.gDen).Equal(b.Mul(&c.y1, &c.yFactor)) {
			t.Fatalf("chart coordinates disagree for input %d", i)
		}
	}
}

func TestSnarkInverseSixthRoot(t *testing.T) {
	for i := range 256 {
		k := fp.NewElement(uint64(i))
		var root, check fp.Element
		expected := !k.IsZero() && sixthRootG1(&root, &k)
		r, inv, ok := inverseSixthRootFp(&k)
		if ok != expected {
			t.Fatalf("sixth-power classification for %d", i)
		}
		if !ok {
			continue
		}
		check.Cube(&r).Square(&check)
		if !check.Equal(&inv) || !check.Mul(&check, &k).IsOne() {
			t.Fatalf("incorrect reciprocal sixth root for %d", i)
		}
	}
}

// encodeSnarkYG1 encodes y and the rank of x among the cube roots of y²−b.
// This experimental format uses increasing field order and reserves rank 3 for infinity.
func encodeSnarkYG1(p *G1Affine) (out [fp.Bytes]byte) {
	if p.IsInfinity() {
		out[0] = 0xc0
		return
	}
	writeG1Coordinate(out[:], &p.Y)
	out[0] |= cubeRankG1(&p.X) << 6
	return
}

// decodeSnarkYG1 parses exactly one canonical y-coordinate encoding and checks subgroup membership.
func decodeSnarkYG1(p *G1Affine, in []byte) error {
	var wire [fp.Bytes]byte
	if len(in) != len(wire) {
		return errors.New("invalid y-coordinate encoding size")
	}
	copy(wire[:], in)
	rank := wire[0] >> 6
	wire[0] &= 63
	if rank == 3 {
		if wire != ([len(wire)]byte{}) {
			return errors.New("invalid infinity encoding")
		}
		p.SetInfinity()
		return nil
	}

	var q G1Affine
	if err := readG1Coordinate(wire[:], &q.Y); err != nil {
		return err
	}
	var rad fp.Element
	rad.Square(&q.Y).Sub(&rad, &bCurveCoeff)
	if q.X.Cbrt(&rad) == nil || !selectCubeG1(&q.X, rank) || !q.IsInSubGroup() {
		return errors.New("invalid y-coordinate point")
	}
	*p = q
	return nil
}

// Standalone G2 comparison using the same subfield chart as the mixed block.
// Here decompression takes one Fp cube root and the G1 recovery is independent.
func snarkSubfieldBytes(p *G2Affine) (b [SizeOfG2AffineCompressed]byte) {
	z0, z1, ok := p.subfieldProject()
	if !ok {
		return p.Bytes()
	}
	writeG1Coordinate(b[:], &z0)
	writeG1Coordinate(b[fp.Bytes:], &z1)
	b[0] |= cubeRankG1(&p.X.A1) << 5
	return
}

func snarkSubfieldDecode(wire []byte) (G2Affine, error) {
	var p G2Affine
	if len(wire) != SizeOfG2AffineCompressed {
		return p, errSnarkBlock
	}
	if wire[0]&0x80 != 0 {
		if _, err := p.SetBytes(wire); err != nil {
			return G2Affine{}, err
		}
		if _, _, ok := p.subfieldProject(); ok {
			return G2Affine{}, errSnarkBlock
		}
		return p, nil
	}
	b := [SizeOfG2AffineCompressed]byte(wire)
	rank := b[0] >> 5
	b[0] &= 0x1f
	var z0, z1 fp.Element
	if rank > 2 || readG1Coordinate(b[:fp.Bytes], &z0) != nil || readG1Coordinate(b[fp.Bytes:], &z1) != nil {
		return G2Affine{}, errSnarkBlock
	}
	t, g, ok := invertSnarkChart(&p, &z0, &z1)
	if !ok || p.X.A1.Cbrt(&g) == nil || !selectCubeG1(&p.X.A1, rank) {
		return G2Affine{}, errSnarkBlock
	}
	p.X.A0.Mul(&p.X.A1, &t)
	if !p.IsInSubGroup() {
		return G2Affine{}, errSnarkBlock
	}
	return p, nil
}

type snarkLayout struct {
	name, blocks string
	evaluations  bool
}

// 1, 2, 3 are compressed G1 singletons, doubles and triples. B is native
// compressed G2, K is the standalone G2 subfield chart, Y is y-encoded G1,
// M is mixed, and R and S are raw G1 and G2.
var snarkLayouts = []snarkLayout{
	{"Groth16/Raw", "RSR", false}, {"Groth16/Native", "1B1", false},
	{"Groth16/DoubleG1+G2", "2B", false}, {"Groth16/Mixed+G1", "M1", false},
	{"Groth16/DoubleG1+SubfieldG2", "2K", false}, {"Groth16/Mixed+YG1", "MY", false},
	{"PLONK6/Native", "111111", false}, {"PLONK6/ThreeDoubles", "222", false}, {"PLONK6/TwoTriples", "33", false},
	{"PLONK9/Raw", "RRRRRRRRR", true}, {"PLONK9/Native", "111111111", true}, {"PLONK9/FourDoubles+Single", "22221", true},
	{"PLONK9/TwoTriples+ThreeSingles", "33111", true}, {"PLONK9/TwoTriples+Double+Single", "3321", true},
	{"PLONK9/Triple+ThreeDoubles", "3222", true}, {"PLONK9/ThreeTriples", "333", true},
}

func (l snarkLayout) encode(f *snarkFixture, out []byte) []byte {
	i := 0
	for _, block := range l.blocks {
		switch block {
		case '1':
			b := f.g1[i].Bytes()
			out = append(out, b[:]...)
			i++
		case '2':
			b := CompressDoubleG1((*[2]G1Affine)(f.g1[i:]))
			out = append(out, b[:]...)
			i += 2
		case '3':
			b := CompressTripleG1((*[3]G1Affine)(f.g1[i:]))
			out = append(out, b[:]...)
			i += 3
		case 'M':
			b := CompressMixedG1G2(&f.g1[i], &f.g2)
			out = append(out, b[:]...)
			i++
		case 'Y':
			b := encodeSnarkYG1(&f.g1[i])
			out = append(out, b[:]...)
			i++
		case 'K':
			b := snarkSubfieldBytes(&f.g2)
			out = append(out, b[:]...)
		case 'B':
			b := f.g2.Bytes()
			out = append(out, b[:]...)
		case 'R':
			b := f.g1[i].RawBytes()
			out = append(out, b[:]...)
			i++
		case 'S':
			b := f.g2.RawBytes()
			out = append(out, b[:]...)
		}
	}
	if l.evaluations {
		for i := range f.evaluations {
			b := f.evaluations[i].Bytes()
			out = append(out, b[:]...)
		}
	}
	return out
}

func (l snarkLayout) decode(in []byte, f *snarkFixture) error {
	i := 0
	for _, block := range l.blocks {
		var err error
		var n int
		switch block {
		case '1', 'R':
			n, err = f.g1[i].SetBytes(in)
			i++
		case 'Y':
			n = fp.Bytes
			if len(in) < n {
				return errSnarkBlock
			}
			err = decodeSnarkYG1(&f.g1[i], in[:n])
			i++
		case 'K':
			n = 2 * fp.Bytes
			if len(in) < n {
				return errSnarkBlock
			}
			f.g2, err = snarkSubfieldDecode(in[:n])
		case 'B', 'S':
			n, err = f.g2.SetBytes(in)
		case '2':
			n = 2 * fp.Bytes
			if len(in) < n {
				return errSnarkBlock
			}
			*(*[2]G1Affine)(f.g1[i:]), err = DecompressDoubleG1(in[:n])
			i += 2
		case '3':
			n = 3 * fp.Bytes
			if len(in) < n {
				return errSnarkBlock
			}
			*(*[3]G1Affine)(f.g1[i:]), err = DecompressTripleG1(in[:n])
			i += 3
		case 'M':
			n = 3 * fp.Bytes
			if len(in) < n {
				return errSnarkBlock
			}
			f.g1[i], f.g2, err = DecompressMixedG1G2(in[:n])
			i++
		}
		if err != nil {
			return err
		}
		in = in[n:]
	}
	if l.evaluations {
		for i := range f.evaluations {
			if len(in) < fr.Bytes {
				return errSnarkBlock
			}
			if err := f.evaluations[i].SetBytesCanonical(in[:fr.Bytes]); err != nil {
				return err
			}
			in = in[fr.Bytes:]
		}
	}
	if len(in) != 0 {
		return errors.New("excess proof bytes")
	}
	return nil
}

// Native-compressed coordinates and evaluations of two verified gnark proofs
// for y = 677, obtained by iterating x -> x²+1 five times from secret x=0.
// The PLONK fields follow the point order in snarkFixture, then the six scalars.
const snarkGroth16Vector = "aa7898a4c594502d44f46c3bb0e39e48503c49bf0d05ca1b20e80d5d3b775000e6713fa546f31da305b14c4cc1e9a641" +
	"8a42e44bbf31d88b3453e5606cd4c8caedeb0e7054c603265cf48993e31c492a6fbfe752b780c4b90b2a82e1f51d7950" +
	"151a85f51831c2d1bfcb6144cd66fb29e3fbb44cb17b3ad10b09471e0e6543941e4c4df478e4e1f1ce29d272ed04154c" +
	"8d7754049c7ce0adabe66869ea9cdd145eee7fb07b6339026f7e90f3db25c7791f8a4933c28ceea3bf5d2058b4e12277"

const snarkPlonkVector = "b40c89040d25d47c20bd7f41a77a74d678b80cb512d72ccbaf725507ba6aee86e3deee2d29165ae741bfacefaec26e7c" +
	"b09cec93f942e0684ac964788418449e8d2c33ebb8f7c881057f03f9b7de9719098b09fdde00eb52c5f8df4cd76d87de" +
	"97ef6dd9e72fcbcfa57d30041a56ebc8143217c5d2942d2b85b4c7cd9bb83b831872c17c79d7be57b433b0e6c3df6a11" +
	"868df6911a61226453e3ac07bef56d736baadd7ea794ff183ffd3e111f32d2a2dc902a5a9b2651c29ae645173160052f" +
	"82ae3441abe074ab4bb57beed85df66207dd866b9a3a1eef0250db71e7abbd2ed999aafb91e2d9b88556f53208bf8571" +
	"a6d8834a5f718c9c3f63e9e19cb02d017f0ed6d63068075a10585f5880c77e91bdfcabf2ef308e1e5b277c3346e5365b" +
	"b12ae7005ab0082302df3a2c55b1277b350d0a30a5e137c60f1f8233c81e7877912b5dbad23814126cf5a1e4e78e430b" +
	"9267a356f1b5c4c2a1cb967e16747ab24dc0274eb67260be458ef61e5ce393b47f185b177c006291323e59945277d2d3" +
	"983d17c32971860ea2590f40bbf772fbbac38742f9d30b0a9015f12de553b6edf9585a6ff316e08397ead11bfb96f344" +
	"49531ef6ad2347b232fd636f3fec4712c25ddaf79949c323de04939d107be39019dd4eccbf1beb2025812e16252f0545" +
	"ab9f4db26d93a42ea4cb98a7ab40cf0f46c24225be7605eecf0e9b3ce3d9d3c6bc4cd352825f8d6056ad0f59d7d269c0" +
	"42a35cae227fe9b6ac2e8a6ca2f37a69b4617b2a79fd24eaedf4c8aa97159d9c6c887f09bf726c366c7aa119b4be70a9" +
	"a27711dda840175c9684b8343a48b31a037c08ece0f6f4fa0e644105dd8e9fea3f1983ca93cd5a127d0982f2002d5e91"

func TestSnarkProofLayouts(t *testing.T) {
	for _, l := range snarkLayouts {
		t.Run(l.name, func(t *testing.T) {
			for seed := range 13 {
				f := newSnarkFixture(seed)
				if seed == 0 {
					baseline := snarkLayout{blocks: "111111111", evaluations: true}
					known := snarkPlonkVector
					if strings.HasPrefix(l.name, "Groth16/") {
						baseline = snarkLayout{blocks: "1B1"}
						known = snarkGroth16Vector
					}
					wire, err := hex.DecodeString(known)
					if err != nil {
						t.Fatal(err)
					}
					if err := baseline.decode(wire, &f); err != nil {
						t.Fatal(err)
					}
				}
				wire := l.encode(&f, nil)
				var got snarkFixture
				if err := l.decode(wire, &got); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(l.encode(&got, nil), wire) {
					t.Fatal("noncanonical round trip")
				}
				n := 9
				switch {
				case strings.HasPrefix(l.name, "Groth16/"):
					n = 2
					if got.g2 != f.g2 {
						t.Fatal("wrong B")
					}
				case strings.HasPrefix(l.name, "PLONK6/"):
					n = 6
				}
				for i := range n {
					if got.g1[i] != f.g1[i] {
						t.Fatal("point order", i)
					}
				}
				if l.evaluations && f.evaluations != got.evaluations {
					t.Fatal("evaluations")
				}
				if l.decode(wire[:len(wire)-1], &got) == nil {
					t.Fatal("truncated proof")
				}
			}
		})
	}
}

func BenchmarkSnark(b *testing.B) {
	var corpus [16]snarkFixture
	for i := range corpus {
		corpus[i] = newSnarkFixture(i)
	}
	for _, l := range snarkLayouts {
		var wire [len(corpus)][]byte
		for i := range corpus {
			wire[i] = l.encode(&corpus[i], nil)
		}
		b.Run(l.name+"/Encode", func(b *testing.B) {
			dst := make([]byte, 0, len(wire[0]))
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				dst = l.encode(&corpus[i%len(corpus)], dst[:0])
			}
			b.ReportMetric(float64(len(wire[0])), "wire-B")
		})
		b.Run(l.name+"/Decode", func(b *testing.B) {
			var dst snarkFixture
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				if err := l.decode(wire[i%len(wire)], &dst); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(len(wire[0])), "wire-B")
		})
	}
}

// Test and benchmark the fixed-arity primitives independently of the proof layout.
func BenchmarkSnarkPrimitive(b *testing.B) {
	var g1 [16][3]G1Affine
	var g2 [16][3]G2Affine
	for i := range g1 {
		f := newSnarkFixture(i)
		copy(g1[i][:], f.g1[:3])
		for j := range g2[i] {
			g2[i][j].ScalarMultiplication(&f.g2, big.NewInt(int64(j+1)))
		}
	}

	{
		var wires [16][2 * SizeOfG1AffineCompressed]byte
		for j := range wires {
			wires[j] = CompressDoubleG1((*[2]G1Affine)(g1[j][:]))
		}
		b.Run("DoubleG1/Encode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				j := i % len(wires)
				wires[j] = CompressDoubleG1((*[2]G1Affine)(g1[j][:]))
			}
		})
		b.Run("DoubleG1/Decode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				if _, err := DecompressDoubleG1(wires[i%len(wires)][:]); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	{
		var wires [16][3 * SizeOfG1AffineCompressed]byte
		for j := range wires {
			wires[j] = CompressTripleG1((*[3]G1Affine)(g1[j][:]))
		}
		b.Run("TripleG1/Encode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				j := i % len(wires)
				wires[j] = CompressTripleG1((*[3]G1Affine)(g1[j][:]))
			}
		})
		b.Run("TripleG1/Decode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				if _, err := DecompressTripleG1(wires[i%len(wires)][:]); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	{
		var wires [16][2 * SizeOfG2AffineCompressed]byte
		for j := range wires {
			wires[j] = CompressDoubleG2((*[2]G2Affine)(g2[j][:]))
		}
		b.Run("DoubleG2/Encode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				j := i % len(wires)
				wires[j] = CompressDoubleG2((*[2]G2Affine)(g2[j][:]))
			}
		})
		b.Run("DoubleG2/Decode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				if _, err := DecompressDoubleG2(wires[i%len(wires)][:]); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	{
		var wires [16][3 * SizeOfG2AffineCompressed]byte
		for j := range wires {
			wires[j] = CompressTripleG2((*[3]G2Affine)(g2[j][:]))
		}
		b.Run("TripleG2/Encode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				j := i % len(wires)
				wires[j] = CompressTripleG2((*[3]G2Affine)(g2[j][:]))
			}
		})
		b.Run("TripleG2/Decode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				if _, err := DecompressTripleG2(wires[i%len(wires)][:]); err != nil {
					b.Fatal(err)
				}
			}
		})
	}

	{
		var wires [16][3 * fp.Bytes]byte
		for j := range wires {
			wires[j] = CompressMixedG1G2(&g1[j][0], &g2[j][0])
		}
		b.Run("MixedG1G2/Encode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				j := i % len(wires)
				wires[j] = CompressMixedG1G2(&g1[j][0], &g2[j][0])
			}
		})
		b.Run("MixedG1G2/Decode", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				if _, _, err := DecompressMixedG1G2(wires[i%len(wires)][:]); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Each accepted block has exactly one encoding, including exceptional blocks.
func FuzzSnarkCanonical(f *testing.F) {
	points := newSnarkFixture(2)
	pair := CompressDoubleG1((*[2]G1Affine)(points.g1[:]))
	triple := CompressTripleG1((*[3]G1Affine)(points.g1[:]))
	var twist [3]G2Affine
	twist[0] = points.g2
	twist[1].Double(&twist[0])
	twist[2].Add(&twist[0], &twist[1])
	pair2 := CompressDoubleG2((*[2]G2Affine)(twist[:]))
	triple2 := CompressTripleG2(&twist)
	mixed := CompressMixedG1G2(&points.g1[0], &points.g2)
	for i, b := range [][]byte{pair[:], triple[:], pair2[:], triple2[:], mixed[:]} {
		f.Add(uint8(i), b)
	}
	f.Fuzz(func(t *testing.T, kind uint8, b []byte) {
		var encoded []byte
		switch kind % 5 {
		case 0:
			p, err := DecompressDoubleG1(b)
			if err != nil {
				return
			}
			w := CompressDoubleG1(&p)
			encoded = w[:]
		case 1:
			p, err := DecompressTripleG1(b)
			if err != nil {
				return
			}
			w := CompressTripleG1(&p)
			encoded = w[:]
		case 2:
			p, err := DecompressDoubleG2(b)
			if err != nil {
				return
			}
			w := CompressDoubleG2(&p)
			encoded = w[:]
		case 3:
			p, err := DecompressTripleG2(b)
			if err != nil {
				return
			}
			w := CompressTripleG2(&p)
			encoded = w[:]
		case 4:
			p, q, err := DecompressMixedG1G2(b)
			if err != nil {
				return
			}
			w := CompressMixedG1G2(&p, &q)
			encoded = w[:]
		}
		if !bytes.Equal(encoded, b) {
			t.Fatal("accepted noncanonical encoding")
		}
	})
}
