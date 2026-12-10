// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by the BSD-style license in LICENSE.p256.

//go:build !purego

// Adapted from Go 1.27.5 crypto/internal/fips140/nistec/p256_asm_arm64.s.
// The field reduction follows Gueron and Krasnov, https://eprint.iacr.org/2013/816.

#include "textflag.h"

#define res_ptr R0
#define a_ptr R1
#define b_ptr R2

#define acc0 R3
#define acc1 R4
#define acc2 R5
#define acc3 R6

#define acc4 R7
#define acc5 R8
#define acc6 R9
#define acc7 R10
#define t0 R11
#define t1 R12
#define t2 R13
#define t3 R14
#define const0 R15
#define const1 R16

#define hlp0 R17

#define x0 R19
#define x1 R20
#define x2 R21
#define x3 R22
#define y0 R23
#define y1 R24
#define y2 R25
#define y3 R26

// func p256Mul(res, in1, in2 *Element)
TEXT ·p256Mul(SB), NOSPLIT, $0-24
	MOVD res+0(FP), res_ptr
	MOVD in1+8(FP), a_ptr
	MOVD in2+16(FP), b_ptr

	MOVD $0x00000000ffffffff, const0
	MOVD $0xffffffff00000001, const1

	LDP 0*16(a_ptr), (x0, x1)
	LDP 1*16(a_ptr), (x2, x3)

	LDP 0*16(b_ptr), (y0, y1)
	LDP 1*16(b_ptr), (y2, y3)

	// y[0] * x
	MUL   y0, x0, acc0
	UMULH y0, x0, acc1

	MUL   y0, x1, t0
	ADDS  t0, acc1
	UMULH y0, x1, acc2

	MUL   y0, x2, t0
	ADCS  t0, acc2
	UMULH y0, x2, acc3

	MUL   y0, x3, t0
	ADCS  t0, acc3
	UMULH y0, x3, acc4
	ADC   $0, acc4

	// First reduction step
	ADDS  acc0<<32, acc1, acc1
	LSR   $32, acc0, t0
	MUL   acc0, const1, t1
	UMULH acc0, const1, acc0
	ADCS  t0, acc2
	ADCS  t1, acc3
	ADC   $0, acc0

	// y[1] * x
	MUL   y1, x0, t0
	ADDS  t0, acc1
	UMULH y1, x0, t1

	MUL   y1, x1, t0
	ADCS  t0, acc2
	UMULH y1, x1, t2

	MUL   y1, x2, t0
	ADCS  t0, acc3
	UMULH y1, x2, t3

	MUL   y1, x3, t0
	ADCS  t0, acc4
	UMULH y1, x3, hlp0
	ADC   $0, ZR, acc5

	ADDS t1, acc2
	ADCS t2, acc3
	ADCS t3, acc4
	ADC  hlp0, acc5

	// Second reduction step
	ADDS  acc1<<32, acc2, acc2
	LSR   $32, acc1, t0
	MUL   acc1, const1, t1
	UMULH acc1, const1, acc1
	ADCS  t0, acc3
	ADCS  t1, acc0
	ADC   $0, acc1

	// y[2] * x
	MUL   y2, x0, t0
	ADDS  t0, acc2
	UMULH y2, x0, t1

	MUL   y2, x1, t0
	ADCS  t0, acc3
	UMULH y2, x1, t2

	MUL   y2, x2, t0
	ADCS  t0, acc4
	UMULH y2, x2, t3

	MUL   y2, x3, t0
	ADCS  t0, acc5
	UMULH y2, x3, hlp0
	ADC   $0, ZR, acc6

	ADDS t1, acc3
	ADCS t2, acc4
	ADCS t3, acc5
	ADC  hlp0, acc6

	// Third reduction step
	ADDS  acc2<<32, acc3, acc3
	LSR   $32, acc2, t0
	MUL   acc2, const1, t1
	UMULH acc2, const1, acc2
	ADCS  t0, acc0
	ADCS  t1, acc1
	ADC   $0, acc2

	// y[3] * x
	MUL   y3, x0, t0
	ADDS  t0, acc3
	UMULH y3, x0, t1

	MUL   y3, x1, t0
	ADCS  t0, acc4
	UMULH y3, x1, t2

	MUL   y3, x2, t0
	ADCS  t0, acc5
	UMULH y3, x2, t3

	MUL   y3, x3, t0
	ADCS  t0, acc6
	UMULH y3, x3, hlp0
	ADC   $0, ZR, acc7

	ADDS t1, acc4
	ADCS t2, acc5
	ADCS t3, acc6
	ADC  hlp0, acc7

	// Last reduction step
	ADDS  acc3<<32, acc0, acc0
	LSR   $32, acc3, t0
	MUL   acc3, const1, t1
	UMULH acc3, const1, acc3
	ADCS  t0, acc1
	ADCS  t1, acc2
	ADC   $0, acc3

	// Add bits [511:256] of the mul result
	ADDS acc4, acc0, acc0
	ADCS acc5, acc1, acc1
	ADCS acc6, acc2, acc2
	ADCS acc7, acc3, acc3
	ADC  $0, ZR, acc4

	SUBS $-1, acc0, t0
	SBCS const0, acc1, t1
	SBCS $0, acc2, t2
	SBCS const1, acc3, t3
	SBCS $0, acc4, acc4

	CSEL CS, t0, acc0, y0
	CSEL CS, t1, acc1, y1
	CSEL CS, t2, acc2, y2
	CSEL CS, t3, acc3, y3

	STP (y0, y1), 0*16(res_ptr)
	STP (y2, y3), 1*16(res_ptr)
	RET

// func p256Square(res, in *Element)
TEXT ·p256Square(SB), NOSPLIT, $0-16
	MOVD res+0(FP), res_ptr
	MOVD in+8(FP), a_ptr

	MOVD $0x00000000ffffffff, const0
	MOVD $0xffffffff00000001, const1

	LDP 0*16(a_ptr), (x0, x1)
	LDP 1*16(a_ptr), (x2, x3)

	// x[1:] * x[0]
	MUL   x0, x1, acc1
	UMULH x0, x1, acc2

	MUL   x0, x2, t0
	ADDS  t0, acc2, acc2
	UMULH x0, x2, acc3

	MUL   x0, x3, t0
	ADCS  t0, acc3, acc3
	UMULH x0, x3, acc4
	ADC   $0, acc4, acc4

	// x[2:] * x[1]
	MUL   x1, x2, t0
	ADDS  t0, acc3
	UMULH x1, x2, t1
	ADCS  t1, acc4
	ADC   $0, ZR, acc5

	MUL   x1, x3, t0
	ADDS  t0, acc4
	UMULH x1, x3, t1
	ADC   t1, acc5

	// x[3] * x[2]
	MUL   x2, x3, t0
	ADDS  t0, acc5
	UMULH x2, x3, acc6
	ADC   $0, acc6

	MOVD $0, acc7

	// *2
	ADDS acc1, acc1
	ADCS acc2, acc2
	ADCS acc3, acc3
	ADCS acc4, acc4
	ADCS acc5, acc5
	ADCS acc6, acc6
	ADC  $0, acc7

	// Missing products
	MUL   x0, x0, acc0
	UMULH x0, x0, t0
	ADDS  t0, acc1, acc1

	MUL   x1, x1, t0
	ADCS  t0, acc2, acc2
	UMULH x1, x1, t1
	ADCS  t1, acc3, acc3

	MUL   x2, x2, t0
	ADCS  t0, acc4, acc4
	UMULH x2, x2, t1
	ADCS  t1, acc5, acc5

	MUL   x3, x3, t0
	ADCS  t0, acc6, acc6
	UMULH x3, x3, t1
	ADCS  t1, acc7, acc7

	// First reduction step
	ADDS  acc0<<32, acc1, acc1
	LSR   $32, acc0, t0
	MUL   acc0, const1, t1
	UMULH acc0, const1, acc0
	ADCS  t0, acc2, acc2
	ADCS  t1, acc3, acc3
	ADC   $0, acc0, acc0

	// Second reduction step
	ADDS  acc1<<32, acc2, acc2
	LSR   $32, acc1, t0
	MUL   acc1, const1, t1
	UMULH acc1, const1, acc1
	ADCS  t0, acc3, acc3
	ADCS  t1, acc0, acc0
	ADC   $0, acc1, acc1

	// Third reduction step
	ADDS  acc2<<32, acc3, acc3
	LSR   $32, acc2, t0
	MUL   acc2, const1, t1
	UMULH acc2, const1, acc2
	ADCS  t0, acc0, acc0
	ADCS  t1, acc1, acc1
	ADC   $0, acc2, acc2

	// Last reduction step
	ADDS  acc3<<32, acc0, acc0
	LSR   $32, acc3, t0
	MUL   acc3, const1, t1
	UMULH acc3, const1, acc3
	ADCS  t0, acc1, acc1
	ADCS  t1, acc2, acc2
	ADC   $0, acc3, acc3

	// Add bits [511:256] of the sqr result
	ADDS acc4, acc0, acc0
	ADCS acc5, acc1, acc1
	ADCS acc6, acc2, acc2
	ADCS acc7, acc3, acc3
	ADC  $0, ZR, acc4

	SUBS $-1, acc0, t0
	SBCS const0, acc1, t1
	SBCS $0, acc2, t2
	SBCS const1, acc3, t3
	SBCS $0, acc4, acc4

	CSEL CS, t0, acc0, y0
	CSEL CS, t1, acc1, y1
	CSEL CS, t2, acc2, y2
	CSEL CS, t3, acc3, y3

	STP (y0, y1), 0*16(res_ptr)
	STP (y2, y3), 1*16(res_ptr)
	RET
