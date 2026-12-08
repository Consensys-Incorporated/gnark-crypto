// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

//go:build !purego

#include "textflag.h"

// func p256SelectGenerator(out *G1Affine, row *p256GeneratorRow, index int)
TEXT ·p256SelectGenerator(SB), NOSPLIT, $0-24
	MOVQ    out+0(FP), DI
	MOVQ    row+8(FP), SI
	MOVQ    index+16(FP), AX
	MOVQ    AX, X8
	PSHUFD  $0, X8, X8
	PXOR    X9, X9
	PCMPEQL X10, X10
	PXOR    X0, X0
	PXOR    X1, X1
	PXOR    X2, X2
	PXOR    X3, X3
	MOVQ    $32, CX

loop:
	MOVOU   X9, X4
	PCMPEQL X8, X4
	PSUBL   X10, X9
	MOVOU   (SI), X5
	MOVOU   16(SI), X6
	MOVOU   32(SI), X7
	MOVOU   48(SI), X11
	PAND    X4, X5
	PAND    X4, X6
	PAND    X4, X7
	PAND    X4, X11
	POR     X5, X0
	POR     X6, X1
	POR     X7, X2
	POR     X11, X3
	ADDQ    $64, SI
	DECQ    CX
	JNZ     loop
	MOVOU   X0, (DI)
	MOVOU   X1, 16(DI)
	MOVOU   X2, 32(DI)
	MOVOU   X3, 48(DI)
	RET
