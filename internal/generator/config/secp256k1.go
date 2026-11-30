package config

var SECP256K1 = Curve{
	Name:             "secp256k1",
	CurvePackage:     "secp256k1",
	EnumID:           "SECP256k1",
	FrModulus:        "115792089237316195423570985008687907852837564279074904382605163141518161494337",
	FpModulus:        "115792089237316195423570985008687907853269984665640564039457584007908834671663",
	NoFieldSuite:     true,
	ECDSAKeyRecovery: true,
	G1: Point{
		CoordType:        "fp.Element",
		CoordExtDegree:   1,
		PointName:        "g1",
		GLV:              true,
		CofactorCleaning: false,
		CRange:           []int{4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	},
	// RFC 9380 section 8.7 and Appendix E.1.
	HashE1RFC9380: &HashSuiteSswu{
		A: []string{"0x3f8731abdd661adca08a5558f0f5d272e953d363cb6f0e5d405447c01a444533"},
		B: []string{"1771"},
		Z: []int{-11},
		Isogeny: &Isogeny{
			XMap: RationalPolynomial{
				Num: [][]string{
					{"0x8e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38daaaaa8c7"},
					{"0x7d3d4c80bc321d5b9f315cea7fd44c5d595d2fc0bf63b92dfff1044f17c6581"},
					{"0x534c328d23f234e6e2a413deca25caece4506144037c40314ecbd0b53d9dd262"},
					{"0x8e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38e38daaaaa88c"},
				},
				Den: [][]string{
					{"0xd35771193d94918a9ca34ccbb7b640dd86cd409542f8487d9fe6b745781eb49b"},
					{"0xedadc6f64383dc1df7c4b2d51b54225406d36b641f5e41bbc52a56612a8c6d14"},
				},
			},
			YMap: RationalPolynomial{
				Num: [][]string{
					{"0x4bda12f684bda12f684bda12f684bda12f684bda12f684bda12f684b8e38e23c"},
					{"0xc75e0c32d5cb7c0fa9d0a54b12a0a6d5647ab046d686da6fdffc90fc201d71a3"},
					{"0x29a6194691f91a73715209ef6512e576722830a201be2018a765e85a9ecee931"},
					{"0x2f684bda12f684bda12f684bda12f684bda12f684bda12f684bda12f38e38d84"},
				},
				Den: [][]string{
					{"0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffefffff93b"},
					{"0x7a06534bb8bdb49fd5e9e6632722c2989467c1bfc8e8d978dfb425d2685c2573"},
					{"0x6484aa716545ca2cf3a70c3fa8fe337e0a3d21162f0d6299a7bf8192bfd2a76f"},
				},
			},
		},
	},
	HashE1: &HashSuiteSvdw{
		z:  []string{"1"},
		c1: []string{"8"},
		c2: []string{"57896044618658097711785492504343953926634992332820282019728792003954417335831"},
		c3: []string{"10388779673325959979325452626823788324994718367665745800388075445979975427086"},
		c4: []string{"77194726158210796949047323339125271902179989777093709359638389338605889781098"},
	},
}

func init() {
	addCurve(&SECP256K1)
}
