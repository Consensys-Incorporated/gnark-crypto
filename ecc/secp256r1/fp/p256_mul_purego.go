// Copyright (c) 2015-2020 The fiat-crypto Authors. All rights reserved.
// See LICENSE.p256 for the license.

//go:build purego || (!amd64 && !arm64)

package fp

import "math/bits"

// These word-by-word Montgomery routines come from fiat-crypto v0.0.9 via
// Go 1.27.5 crypto/internal/fips140/nistec/fiat/p256_fiat64.go.
// Element uses the same saturated four-limb representation with R = 2²⁵⁶.
type p256Uint1 uint64

// p256CmovznzU64 is a single-word conditional move.
//
// Postconditions:
//
//	out1 = (if arg1 = 0 then arg2 else arg3)
//
// Input Bounds:
//
//	arg1: [0x0 ~> 0x1]
//	arg2: [0x0 ~> 0xffffffffffffffff]
//	arg3: [0x0 ~> 0xffffffffffffffff]
//
// Output Bounds:
//
//	out1: [0x0 ~> 0xffffffffffffffff]
func p256CmovznzU64(out1 *uint64, arg1 p256Uint1, arg2 uint64, arg3 uint64) {
	x1 := (uint64(arg1) * 0xffffffffffffffff)
	x2 := ((x1 & arg3) | ((^x1) & arg2))
	*out1 = x2
}

// p256Mul multiplies two field elements in the Montgomery domain.
//
// Preconditions:
//
//	0 ≤ eval arg1 < m
//	0 ≤ eval arg2 < m
//
// Postconditions:
//
//	eval (from_montgomery out1) mod m = (eval (from_montgomery arg1) * eval (from_montgomery arg2)) mod m
//	0 ≤ eval out1 < m
func p256Mul(out1 *Element, arg1 *Element, arg2 *Element) {
	x1 := arg1[1]
	x2 := arg1[2]
	x3 := arg1[3]
	x4 := arg1[0]
	var x5 uint64
	var x6 uint64
	x6, x5 = bits.Mul64(x4, arg2[3])
	var x7 uint64
	var x8 uint64
	x8, x7 = bits.Mul64(x4, arg2[2])
	var x9 uint64
	var x10 uint64
	x10, x9 = bits.Mul64(x4, arg2[1])
	var x11 uint64
	var x12 uint64
	x12, x11 = bits.Mul64(x4, arg2[0])
	var x13 uint64
	var x14 uint64
	x13, x14 = bits.Add64(x12, x9, uint64(0x0))
	var x15 uint64
	var x16 uint64
	x15, x16 = bits.Add64(x10, x7, uint64(p256Uint1(x14)))
	var x17 uint64
	var x18 uint64
	x17, x18 = bits.Add64(x8, x5, uint64(p256Uint1(x16)))
	x19 := (uint64(p256Uint1(x18)) + x6)
	var x20 uint64
	var x21 uint64
	x21, x20 = bits.Mul64(x11, 0xffffffff00000001)
	var x22 uint64
	var x23 uint64
	x23, x22 = bits.Mul64(x11, 0xffffffff)
	var x24 uint64
	var x25 uint64
	x25, x24 = bits.Mul64(x11, 0xffffffffffffffff)
	var x26 uint64
	var x27 uint64
	x26, x27 = bits.Add64(x25, x22, uint64(0x0))
	x28 := (uint64(p256Uint1(x27)) + x23)
	var x30 uint64
	_, x30 = bits.Add64(x11, x24, uint64(0x0))
	var x31 uint64
	var x32 uint64
	x31, x32 = bits.Add64(x13, x26, uint64(p256Uint1(x30)))
	var x33 uint64
	var x34 uint64
	x33, x34 = bits.Add64(x15, x28, uint64(p256Uint1(x32)))
	var x35 uint64
	var x36 uint64
	x35, x36 = bits.Add64(x17, x20, uint64(p256Uint1(x34)))
	var x37 uint64
	var x38 uint64
	x37, x38 = bits.Add64(x19, x21, uint64(p256Uint1(x36)))
	var x39 uint64
	var x40 uint64
	x40, x39 = bits.Mul64(x1, arg2[3])
	var x41 uint64
	var x42 uint64
	x42, x41 = bits.Mul64(x1, arg2[2])
	var x43 uint64
	var x44 uint64
	x44, x43 = bits.Mul64(x1, arg2[1])
	var x45 uint64
	var x46 uint64
	x46, x45 = bits.Mul64(x1, arg2[0])
	var x47 uint64
	var x48 uint64
	x47, x48 = bits.Add64(x46, x43, uint64(0x0))
	var x49 uint64
	var x50 uint64
	x49, x50 = bits.Add64(x44, x41, uint64(p256Uint1(x48)))
	var x51 uint64
	var x52 uint64
	x51, x52 = bits.Add64(x42, x39, uint64(p256Uint1(x50)))
	x53 := (uint64(p256Uint1(x52)) + x40)
	var x54 uint64
	var x55 uint64
	x54, x55 = bits.Add64(x31, x45, uint64(0x0))
	var x56 uint64
	var x57 uint64
	x56, x57 = bits.Add64(x33, x47, uint64(p256Uint1(x55)))
	var x58 uint64
	var x59 uint64
	x58, x59 = bits.Add64(x35, x49, uint64(p256Uint1(x57)))
	var x60 uint64
	var x61 uint64
	x60, x61 = bits.Add64(x37, x51, uint64(p256Uint1(x59)))
	var x62 uint64
	var x63 uint64
	x62, x63 = bits.Add64(uint64(p256Uint1(x38)), x53, uint64(p256Uint1(x61)))
	var x64 uint64
	var x65 uint64
	x65, x64 = bits.Mul64(x54, 0xffffffff00000001)
	var x66 uint64
	var x67 uint64
	x67, x66 = bits.Mul64(x54, 0xffffffff)
	var x68 uint64
	var x69 uint64
	x69, x68 = bits.Mul64(x54, 0xffffffffffffffff)
	var x70 uint64
	var x71 uint64
	x70, x71 = bits.Add64(x69, x66, uint64(0x0))
	x72 := (uint64(p256Uint1(x71)) + x67)
	var x74 uint64
	_, x74 = bits.Add64(x54, x68, uint64(0x0))
	var x75 uint64
	var x76 uint64
	x75, x76 = bits.Add64(x56, x70, uint64(p256Uint1(x74)))
	var x77 uint64
	var x78 uint64
	x77, x78 = bits.Add64(x58, x72, uint64(p256Uint1(x76)))
	var x79 uint64
	var x80 uint64
	x79, x80 = bits.Add64(x60, x64, uint64(p256Uint1(x78)))
	var x81 uint64
	var x82 uint64
	x81, x82 = bits.Add64(x62, x65, uint64(p256Uint1(x80)))
	x83 := (uint64(p256Uint1(x82)) + uint64(p256Uint1(x63)))
	var x84 uint64
	var x85 uint64
	x85, x84 = bits.Mul64(x2, arg2[3])
	var x86 uint64
	var x87 uint64
	x87, x86 = bits.Mul64(x2, arg2[2])
	var x88 uint64
	var x89 uint64
	x89, x88 = bits.Mul64(x2, arg2[1])
	var x90 uint64
	var x91 uint64
	x91, x90 = bits.Mul64(x2, arg2[0])
	var x92 uint64
	var x93 uint64
	x92, x93 = bits.Add64(x91, x88, uint64(0x0))
	var x94 uint64
	var x95 uint64
	x94, x95 = bits.Add64(x89, x86, uint64(p256Uint1(x93)))
	var x96 uint64
	var x97 uint64
	x96, x97 = bits.Add64(x87, x84, uint64(p256Uint1(x95)))
	x98 := (uint64(p256Uint1(x97)) + x85)
	var x99 uint64
	var x100 uint64
	x99, x100 = bits.Add64(x75, x90, uint64(0x0))
	var x101 uint64
	var x102 uint64
	x101, x102 = bits.Add64(x77, x92, uint64(p256Uint1(x100)))
	var x103 uint64
	var x104 uint64
	x103, x104 = bits.Add64(x79, x94, uint64(p256Uint1(x102)))
	var x105 uint64
	var x106 uint64
	x105, x106 = bits.Add64(x81, x96, uint64(p256Uint1(x104)))
	var x107 uint64
	var x108 uint64
	x107, x108 = bits.Add64(x83, x98, uint64(p256Uint1(x106)))
	var x109 uint64
	var x110 uint64
	x110, x109 = bits.Mul64(x99, 0xffffffff00000001)
	var x111 uint64
	var x112 uint64
	x112, x111 = bits.Mul64(x99, 0xffffffff)
	var x113 uint64
	var x114 uint64
	x114, x113 = bits.Mul64(x99, 0xffffffffffffffff)
	var x115 uint64
	var x116 uint64
	x115, x116 = bits.Add64(x114, x111, uint64(0x0))
	x117 := (uint64(p256Uint1(x116)) + x112)
	var x119 uint64
	_, x119 = bits.Add64(x99, x113, uint64(0x0))
	var x120 uint64
	var x121 uint64
	x120, x121 = bits.Add64(x101, x115, uint64(p256Uint1(x119)))
	var x122 uint64
	var x123 uint64
	x122, x123 = bits.Add64(x103, x117, uint64(p256Uint1(x121)))
	var x124 uint64
	var x125 uint64
	x124, x125 = bits.Add64(x105, x109, uint64(p256Uint1(x123)))
	var x126 uint64
	var x127 uint64
	x126, x127 = bits.Add64(x107, x110, uint64(p256Uint1(x125)))
	x128 := (uint64(p256Uint1(x127)) + uint64(p256Uint1(x108)))
	var x129 uint64
	var x130 uint64
	x130, x129 = bits.Mul64(x3, arg2[3])
	var x131 uint64
	var x132 uint64
	x132, x131 = bits.Mul64(x3, arg2[2])
	var x133 uint64
	var x134 uint64
	x134, x133 = bits.Mul64(x3, arg2[1])
	var x135 uint64
	var x136 uint64
	x136, x135 = bits.Mul64(x3, arg2[0])
	var x137 uint64
	var x138 uint64
	x137, x138 = bits.Add64(x136, x133, uint64(0x0))
	var x139 uint64
	var x140 uint64
	x139, x140 = bits.Add64(x134, x131, uint64(p256Uint1(x138)))
	var x141 uint64
	var x142 uint64
	x141, x142 = bits.Add64(x132, x129, uint64(p256Uint1(x140)))
	x143 := (uint64(p256Uint1(x142)) + x130)
	var x144 uint64
	var x145 uint64
	x144, x145 = bits.Add64(x120, x135, uint64(0x0))
	var x146 uint64
	var x147 uint64
	x146, x147 = bits.Add64(x122, x137, uint64(p256Uint1(x145)))
	var x148 uint64
	var x149 uint64
	x148, x149 = bits.Add64(x124, x139, uint64(p256Uint1(x147)))
	var x150 uint64
	var x151 uint64
	x150, x151 = bits.Add64(x126, x141, uint64(p256Uint1(x149)))
	var x152 uint64
	var x153 uint64
	x152, x153 = bits.Add64(x128, x143, uint64(p256Uint1(x151)))
	var x154 uint64
	var x155 uint64
	x155, x154 = bits.Mul64(x144, 0xffffffff00000001)
	var x156 uint64
	var x157 uint64
	x157, x156 = bits.Mul64(x144, 0xffffffff)
	var x158 uint64
	var x159 uint64
	x159, x158 = bits.Mul64(x144, 0xffffffffffffffff)
	var x160 uint64
	var x161 uint64
	x160, x161 = bits.Add64(x159, x156, uint64(0x0))
	x162 := (uint64(p256Uint1(x161)) + x157)
	var x164 uint64
	_, x164 = bits.Add64(x144, x158, uint64(0x0))
	var x165 uint64
	var x166 uint64
	x165, x166 = bits.Add64(x146, x160, uint64(p256Uint1(x164)))
	var x167 uint64
	var x168 uint64
	x167, x168 = bits.Add64(x148, x162, uint64(p256Uint1(x166)))
	var x169 uint64
	var x170 uint64
	x169, x170 = bits.Add64(x150, x154, uint64(p256Uint1(x168)))
	var x171 uint64
	var x172 uint64
	x171, x172 = bits.Add64(x152, x155, uint64(p256Uint1(x170)))
	x173 := (uint64(p256Uint1(x172)) + uint64(p256Uint1(x153)))
	var x174 uint64
	var x175 uint64
	x174, x175 = bits.Sub64(x165, 0xffffffffffffffff, uint64(0x0))
	var x176 uint64
	var x177 uint64
	x176, x177 = bits.Sub64(x167, 0xffffffff, uint64(p256Uint1(x175)))
	var x178 uint64
	var x179 uint64
	x178, x179 = bits.Sub64(x169, uint64(0x0), uint64(p256Uint1(x177)))
	var x180 uint64
	var x181 uint64
	x180, x181 = bits.Sub64(x171, 0xffffffff00000001, uint64(p256Uint1(x179)))
	var x183 uint64
	_, x183 = bits.Sub64(x173, uint64(0x0), uint64(p256Uint1(x181)))
	var x184 uint64
	p256CmovznzU64(&x184, p256Uint1(x183), x174, x165)
	var x185 uint64
	p256CmovznzU64(&x185, p256Uint1(x183), x176, x167)
	var x186 uint64
	p256CmovznzU64(&x186, p256Uint1(x183), x178, x169)
	var x187 uint64
	p256CmovznzU64(&x187, p256Uint1(x183), x180, x171)
	out1[0] = x184
	out1[1] = x185
	out1[2] = x186
	out1[3] = x187
}

// p256Square squares a field element in the Montgomery domain.
//
// Preconditions:
//
//	0 ≤ eval arg1 < m
//
// Postconditions:
//
//	eval (from_montgomery out1) mod m = (eval (from_montgomery arg1) * eval (from_montgomery arg1)) mod m
//	0 ≤ eval out1 < m
func p256Square(out1 *Element, arg1 *Element) {
	x1 := arg1[1]
	x2 := arg1[2]
	x3 := arg1[3]
	x4 := arg1[0]
	var x5 uint64
	var x6 uint64
	x6, x5 = bits.Mul64(x4, arg1[3])
	var x7 uint64
	var x8 uint64
	x8, x7 = bits.Mul64(x4, arg1[2])
	var x9 uint64
	var x10 uint64
	x10, x9 = bits.Mul64(x4, arg1[1])
	var x11 uint64
	var x12 uint64
	x12, x11 = bits.Mul64(x4, arg1[0])
	var x13 uint64
	var x14 uint64
	x13, x14 = bits.Add64(x12, x9, uint64(0x0))
	var x15 uint64
	var x16 uint64
	x15, x16 = bits.Add64(x10, x7, uint64(p256Uint1(x14)))
	var x17 uint64
	var x18 uint64
	x17, x18 = bits.Add64(x8, x5, uint64(p256Uint1(x16)))
	x19 := (uint64(p256Uint1(x18)) + x6)
	var x20 uint64
	var x21 uint64
	x21, x20 = bits.Mul64(x11, 0xffffffff00000001)
	var x22 uint64
	var x23 uint64
	x23, x22 = bits.Mul64(x11, 0xffffffff)
	var x24 uint64
	var x25 uint64
	x25, x24 = bits.Mul64(x11, 0xffffffffffffffff)
	var x26 uint64
	var x27 uint64
	x26, x27 = bits.Add64(x25, x22, uint64(0x0))
	x28 := (uint64(p256Uint1(x27)) + x23)
	var x30 uint64
	_, x30 = bits.Add64(x11, x24, uint64(0x0))
	var x31 uint64
	var x32 uint64
	x31, x32 = bits.Add64(x13, x26, uint64(p256Uint1(x30)))
	var x33 uint64
	var x34 uint64
	x33, x34 = bits.Add64(x15, x28, uint64(p256Uint1(x32)))
	var x35 uint64
	var x36 uint64
	x35, x36 = bits.Add64(x17, x20, uint64(p256Uint1(x34)))
	var x37 uint64
	var x38 uint64
	x37, x38 = bits.Add64(x19, x21, uint64(p256Uint1(x36)))
	var x39 uint64
	var x40 uint64
	x40, x39 = bits.Mul64(x1, arg1[3])
	var x41 uint64
	var x42 uint64
	x42, x41 = bits.Mul64(x1, arg1[2])
	var x43 uint64
	var x44 uint64
	x44, x43 = bits.Mul64(x1, arg1[1])
	var x45 uint64
	var x46 uint64
	x46, x45 = bits.Mul64(x1, arg1[0])
	var x47 uint64
	var x48 uint64
	x47, x48 = bits.Add64(x46, x43, uint64(0x0))
	var x49 uint64
	var x50 uint64
	x49, x50 = bits.Add64(x44, x41, uint64(p256Uint1(x48)))
	var x51 uint64
	var x52 uint64
	x51, x52 = bits.Add64(x42, x39, uint64(p256Uint1(x50)))
	x53 := (uint64(p256Uint1(x52)) + x40)
	var x54 uint64
	var x55 uint64
	x54, x55 = bits.Add64(x31, x45, uint64(0x0))
	var x56 uint64
	var x57 uint64
	x56, x57 = bits.Add64(x33, x47, uint64(p256Uint1(x55)))
	var x58 uint64
	var x59 uint64
	x58, x59 = bits.Add64(x35, x49, uint64(p256Uint1(x57)))
	var x60 uint64
	var x61 uint64
	x60, x61 = bits.Add64(x37, x51, uint64(p256Uint1(x59)))
	var x62 uint64
	var x63 uint64
	x62, x63 = bits.Add64(uint64(p256Uint1(x38)), x53, uint64(p256Uint1(x61)))
	var x64 uint64
	var x65 uint64
	x65, x64 = bits.Mul64(x54, 0xffffffff00000001)
	var x66 uint64
	var x67 uint64
	x67, x66 = bits.Mul64(x54, 0xffffffff)
	var x68 uint64
	var x69 uint64
	x69, x68 = bits.Mul64(x54, 0xffffffffffffffff)
	var x70 uint64
	var x71 uint64
	x70, x71 = bits.Add64(x69, x66, uint64(0x0))
	x72 := (uint64(p256Uint1(x71)) + x67)
	var x74 uint64
	_, x74 = bits.Add64(x54, x68, uint64(0x0))
	var x75 uint64
	var x76 uint64
	x75, x76 = bits.Add64(x56, x70, uint64(p256Uint1(x74)))
	var x77 uint64
	var x78 uint64
	x77, x78 = bits.Add64(x58, x72, uint64(p256Uint1(x76)))
	var x79 uint64
	var x80 uint64
	x79, x80 = bits.Add64(x60, x64, uint64(p256Uint1(x78)))
	var x81 uint64
	var x82 uint64
	x81, x82 = bits.Add64(x62, x65, uint64(p256Uint1(x80)))
	x83 := (uint64(p256Uint1(x82)) + uint64(p256Uint1(x63)))
	var x84 uint64
	var x85 uint64
	x85, x84 = bits.Mul64(x2, arg1[3])
	var x86 uint64
	var x87 uint64
	x87, x86 = bits.Mul64(x2, arg1[2])
	var x88 uint64
	var x89 uint64
	x89, x88 = bits.Mul64(x2, arg1[1])
	var x90 uint64
	var x91 uint64
	x91, x90 = bits.Mul64(x2, arg1[0])
	var x92 uint64
	var x93 uint64
	x92, x93 = bits.Add64(x91, x88, uint64(0x0))
	var x94 uint64
	var x95 uint64
	x94, x95 = bits.Add64(x89, x86, uint64(p256Uint1(x93)))
	var x96 uint64
	var x97 uint64
	x96, x97 = bits.Add64(x87, x84, uint64(p256Uint1(x95)))
	x98 := (uint64(p256Uint1(x97)) + x85)
	var x99 uint64
	var x100 uint64
	x99, x100 = bits.Add64(x75, x90, uint64(0x0))
	var x101 uint64
	var x102 uint64
	x101, x102 = bits.Add64(x77, x92, uint64(p256Uint1(x100)))
	var x103 uint64
	var x104 uint64
	x103, x104 = bits.Add64(x79, x94, uint64(p256Uint1(x102)))
	var x105 uint64
	var x106 uint64
	x105, x106 = bits.Add64(x81, x96, uint64(p256Uint1(x104)))
	var x107 uint64
	var x108 uint64
	x107, x108 = bits.Add64(x83, x98, uint64(p256Uint1(x106)))
	var x109 uint64
	var x110 uint64
	x110, x109 = bits.Mul64(x99, 0xffffffff00000001)
	var x111 uint64
	var x112 uint64
	x112, x111 = bits.Mul64(x99, 0xffffffff)
	var x113 uint64
	var x114 uint64
	x114, x113 = bits.Mul64(x99, 0xffffffffffffffff)
	var x115 uint64
	var x116 uint64
	x115, x116 = bits.Add64(x114, x111, uint64(0x0))
	x117 := (uint64(p256Uint1(x116)) + x112)
	var x119 uint64
	_, x119 = bits.Add64(x99, x113, uint64(0x0))
	var x120 uint64
	var x121 uint64
	x120, x121 = bits.Add64(x101, x115, uint64(p256Uint1(x119)))
	var x122 uint64
	var x123 uint64
	x122, x123 = bits.Add64(x103, x117, uint64(p256Uint1(x121)))
	var x124 uint64
	var x125 uint64
	x124, x125 = bits.Add64(x105, x109, uint64(p256Uint1(x123)))
	var x126 uint64
	var x127 uint64
	x126, x127 = bits.Add64(x107, x110, uint64(p256Uint1(x125)))
	x128 := (uint64(p256Uint1(x127)) + uint64(p256Uint1(x108)))
	var x129 uint64
	var x130 uint64
	x130, x129 = bits.Mul64(x3, arg1[3])
	var x131 uint64
	var x132 uint64
	x132, x131 = bits.Mul64(x3, arg1[2])
	var x133 uint64
	var x134 uint64
	x134, x133 = bits.Mul64(x3, arg1[1])
	var x135 uint64
	var x136 uint64
	x136, x135 = bits.Mul64(x3, arg1[0])
	var x137 uint64
	var x138 uint64
	x137, x138 = bits.Add64(x136, x133, uint64(0x0))
	var x139 uint64
	var x140 uint64
	x139, x140 = bits.Add64(x134, x131, uint64(p256Uint1(x138)))
	var x141 uint64
	var x142 uint64
	x141, x142 = bits.Add64(x132, x129, uint64(p256Uint1(x140)))
	x143 := (uint64(p256Uint1(x142)) + x130)
	var x144 uint64
	var x145 uint64
	x144, x145 = bits.Add64(x120, x135, uint64(0x0))
	var x146 uint64
	var x147 uint64
	x146, x147 = bits.Add64(x122, x137, uint64(p256Uint1(x145)))
	var x148 uint64
	var x149 uint64
	x148, x149 = bits.Add64(x124, x139, uint64(p256Uint1(x147)))
	var x150 uint64
	var x151 uint64
	x150, x151 = bits.Add64(x126, x141, uint64(p256Uint1(x149)))
	var x152 uint64
	var x153 uint64
	x152, x153 = bits.Add64(x128, x143, uint64(p256Uint1(x151)))
	var x154 uint64
	var x155 uint64
	x155, x154 = bits.Mul64(x144, 0xffffffff00000001)
	var x156 uint64
	var x157 uint64
	x157, x156 = bits.Mul64(x144, 0xffffffff)
	var x158 uint64
	var x159 uint64
	x159, x158 = bits.Mul64(x144, 0xffffffffffffffff)
	var x160 uint64
	var x161 uint64
	x160, x161 = bits.Add64(x159, x156, uint64(0x0))
	x162 := (uint64(p256Uint1(x161)) + x157)
	var x164 uint64
	_, x164 = bits.Add64(x144, x158, uint64(0x0))
	var x165 uint64
	var x166 uint64
	x165, x166 = bits.Add64(x146, x160, uint64(p256Uint1(x164)))
	var x167 uint64
	var x168 uint64
	x167, x168 = bits.Add64(x148, x162, uint64(p256Uint1(x166)))
	var x169 uint64
	var x170 uint64
	x169, x170 = bits.Add64(x150, x154, uint64(p256Uint1(x168)))
	var x171 uint64
	var x172 uint64
	x171, x172 = bits.Add64(x152, x155, uint64(p256Uint1(x170)))
	x173 := (uint64(p256Uint1(x172)) + uint64(p256Uint1(x153)))
	var x174 uint64
	var x175 uint64
	x174, x175 = bits.Sub64(x165, 0xffffffffffffffff, uint64(0x0))
	var x176 uint64
	var x177 uint64
	x176, x177 = bits.Sub64(x167, 0xffffffff, uint64(p256Uint1(x175)))
	var x178 uint64
	var x179 uint64
	x178, x179 = bits.Sub64(x169, uint64(0x0), uint64(p256Uint1(x177)))
	var x180 uint64
	var x181 uint64
	x180, x181 = bits.Sub64(x171, 0xffffffff00000001, uint64(p256Uint1(x179)))
	var x183 uint64
	_, x183 = bits.Sub64(x173, uint64(0x0), uint64(p256Uint1(x181)))
	var x184 uint64
	p256CmovznzU64(&x184, p256Uint1(x183), x174, x165)
	var x185 uint64
	p256CmovznzU64(&x185, p256Uint1(x183), x176, x167)
	var x186 uint64
	p256CmovznzU64(&x186, p256Uint1(x183), x178, x169)
	var x187 uint64
	p256CmovznzU64(&x187, p256Uint1(x183), x180, x171)
	out1[0] = x184
	out1[1] = x185
	out1[2] = x186
	out1[3] = x187
}
