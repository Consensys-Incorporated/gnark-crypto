// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

//go:build !purego

#include "textflag.h"

// func p256SelectGenerator(out *G1Affine, row *p256GeneratorRow, index int)
TEXT ·p256SelectGenerator(SB), NOSPLIT, $0-24
	MOVD out+0(FP), R0
	MOVD row+8(FP), R1
	MOVD index+16(FP), R2
	MOVD $0, R3
	VEOR V0.B16, V0.B16, V0.B16
	VEOR V1.B16, V1.B16, V1.B16
	VEOR V2.B16, V2.B16, V2.B16
	VEOR V3.B16, V3.B16, V3.B16

loop:
	VLD1.P 64(R1), [V4.B16, V5.B16, V6.B16, V7.B16]
	CMP    R2, R3
	CSETM  EQ, R4
	VDUP   R4, V16.D2
	VBIT   V16.B16, V4.B16, V0.B16
	VBIT   V16.B16, V5.B16, V1.B16
	VBIT   V16.B16, V6.B16, V2.B16
	VBIT   V16.B16, V7.B16, V3.B16
	ADD    $1, R3
	CMP    $32, R3
	BNE    loop
	VST1   [V0.B16, V1.B16, V2.B16, V3.B16], (R0)
	RET
