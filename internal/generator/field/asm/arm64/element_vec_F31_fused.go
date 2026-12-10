// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package arm64

import (
	"fmt"

	"github.com/consensys/bavard/arm64"
)

// This file generates the fused NEON kernels behind Vector.MulAcc,
// Vector.ScalarMulAcc, Vector.ScalarMulAdd, Vector.FoldPairs and the two row
// steps of the interleaved batch inversion, for 31-bit fields.
//
// Every kernel takes n, the number of blocks of 4 uint32 to process. The main
// loop handles 4 blocks (16 elements) per iteration, emitting each step of the
// computation for the 4 blocks in a row (see the group helpers modAddF31,
// modSubF31, montMulF31) so that independent instructions are in flight; a
// second loop handles the remaining 0..3 blocks one at a time. The batch
// inversion rows are always a multiple of 16 elements wide, so their kernels
// have the main loop only.
//
// Field elements are kept canonical ([0, q)) between steps: the Montgomery
// multiplication (SQDMULH) needs its inputs < 2^31 and returns a canonical
// result, as do the modular add / sub / halve.

// vreg returns the vector register Vi.
func vreg(i int) arm64.VectorRegister {
	if i < 0 || i > 31 {
		panic("invalid vector register index")
	}
	return arm64.VectorRegister(fmt.Sprintf("V%d", i))
}

// vgroup returns k consecutive vector registers starting at Vbase, so that a
// group can be loaded / stored with a single multi-register VLD1 / VST1.
func vgroup(base, k int) []arm64.VectorRegister {
	r := make([]arm64.VectorRegister, k)
	for i := range r {
		r[i] = vreg(base + i)
	}
	return r
}

// ldP loads len(regs) vectors of 4 uint32 from ptr and post-increments ptr.
func (f *FFArm64) ldP(ptr arm64.Register, regs []arm64.VectorRegister) {
	if len(regs) == 1 {
		f.VLD1_P(16, ptr, regs[0].S4())
		return
	}
	f.VLD1_P_Multi(16*len(regs), ptr, regs...)
}

// stP stores len(regs) vectors of 4 uint32 to ptr and post-increments ptr.
func (f *FFArm64) stP(regs []arm64.VectorRegister, ptr arm64.Register) {
	if len(regs) == 1 {
		f.VST1_P(regs[0].S4(), ptr, 16)
		return
	}
	f.VST1_P_Multi(16*len(regs), ptr, regs...)
}

// loopBlocks emits the two loops over n blocks of 4 uint32: 4 blocks per
// iteration, then 1. body(k) must process (and advance the pointers by) k
// blocks.
func (f *FFArm64) loopBlocks(n arm64.Register, body func(k int)) {
	lbl4 := f.NewLabel("loop4x")
	lbl1 := f.NewLabel("loop1x")
	done := f.NewLabel("done")

	f.LABEL(lbl4)
	f.CMP("$4", n)
	f.BLT(lbl1)
	f.SUB(4, n, n)
	body(4)
	f.JMP(lbl4)

	f.LABEL(lbl1)
	f.CBZ(n, done)
	f.SUB(1, n, n)
	body(1)
	f.JMP(lbl1)

	f.LABEL(done)
}

// loop4Blocks emits a loop over n groups of 4 blocks of 4 uint32 (16
// elements). body must process (and advance the pointers by) 4 blocks.
func (f *FFArm64) loop4Blocks(n arm64.Register, body func(k int)) {
	lbl := f.NewLabel("loop4x")
	done := f.NewLabel("done")

	f.LABEL(lbl)
	f.CBZ(n, done)
	f.SUB(1, n, n)
	body(4)
	f.JMP(lbl)

	f.LABEL(done)
}

// f31Consts holds the broadcast constants of the kernels.
type f31Consts struct {
	p, mu arm64.VectorRegister
}

// loadF31Consts broadcasts q and mu into p and mu.
func (f *FFArm64) loadF31Consts(tmp arm64.Register, p, mu arm64.VectorRegister) f31Consts {
	f.VMOVS("$const_q", p)
	f.VDUP(p.SAt(0), p.S4(), "broadcast P")
	f.MOVD("$const_mu", tmp)
	f.VDUP(tmp, mu.S4(), "broadcast MU")
	return f31Consts{p: p, mu: mu}
}

// broadcastScalar loads the uint32 at ptr into every lane of dst.
func (f *FFArm64) broadcastScalar(ptr, tmp arm64.Register, dst arm64.VectorRegister, comment string) {
	f.MOVWU(ptr.At2(0), tmp)
	f.VDUP(tmp, dst.S4(), comment)
}

func (f *FFArm64) generateMulAccVecF31() {
	f.Comment("mulAccVec(res, a, b *Element, n uint64) res[i] += a[i] * b[i]")
	f.Comment("n is the number of blocks of 4 uint32 to process")
	registers := f.FnHeader("mulAccVec", 0, 32)
	defer f.AssertCleanStack(0, 0)

	resPtr := registers.Pop()
	aPtr := registers.Pop()
	bPtr := registers.Pop()
	n := registers.Pop()
	outPtr := registers.Pop()
	tmp := registers.Pop()

	f.LDP("res+0(FP)", resPtr, aPtr)
	f.LDP("b+16(FP)", bPtr, n)
	f.MOVD(resPtr, outPtr)

	c := f.loadF31Consts(tmp, vreg(30), vreg(31))

	f.loopBlocks(n, func(k int) {
		r, a, b := vgroup(0, k), vgroup(4, k), vgroup(8, k)
		t0, t1 := vgroup(12, k), vgroup(16, k)
		f.ldP(aPtr, a)
		f.ldP(bPtr, b)
		f.ldP(resPtr, r)
		f.montMulF31(a, a, b, c.p, c.mu, t0, t1, t1, t0)
		f.modAddF31(t0, r, a, c.p, t1)
		f.stP(t0, outPtr)
	})

	registers.Push(resPtr, aPtr, bPtr, n, outPtr, tmp)
	f.RET()
}

func (f *FFArm64) generateScalarMulAccVecF31() {
	f.Comment("scalarMulAccVec(res, a, c *Element, n uint64) res[i] += a[i] * c")
	f.Comment("n is the number of blocks of 4 uint32 to process")
	registers := f.FnHeader("scalarMulAccVec", 0, 32)
	defer f.AssertCleanStack(0, 0)

	resPtr := registers.Pop()
	aPtr := registers.Pop()
	cPtr := registers.Pop()
	n := registers.Pop()
	outPtr := registers.Pop()
	tmp := registers.Pop()

	f.LDP("res+0(FP)", resPtr, aPtr)
	f.LDP("c+16(FP)", cPtr, n)
	f.MOVD(resPtr, outPtr)

	c := f.loadF31Consts(tmp, vreg(30), vreg(31))
	cV, muC := vreg(28), vreg(29)
	f.broadcastScalar(cPtr, tmp, cV, "broadcast c")
	f.VMUL_S4(c.mu, cV, muC, "muC = mu * c")

	f.loopBlocks(n, func(k int) {
		r, a := vgroup(0, k), vgroup(4, k)
		t0, t1 := vgroup(12, k), vgroup(16, k)
		f.ldP(aPtr, a)
		f.ldP(resPtr, r)
		f.montMulScalarF31(a, a, cV, muC, c.p, t0, t1, t1, t0)
		f.modAddF31(t0, r, a, c.p, t1)
		f.stP(t0, outPtr)
	})

	registers.Push(resPtr, aPtr, cPtr, n, outPtr, tmp)
	f.RET()
}

func (f *FFArm64) generateScalarMulAddVecF31() {
	f.Comment("scalarMulAddVec(res, b, c *Element, n uint64) res[i] = res[i] * c + b[i]")
	f.Comment("n is the number of blocks of 4 uint32 to process")
	registers := f.FnHeader("scalarMulAddVec", 0, 32)
	defer f.AssertCleanStack(0, 0)

	resPtr := registers.Pop()
	bPtr := registers.Pop()
	cPtr := registers.Pop()
	n := registers.Pop()
	outPtr := registers.Pop()
	tmp := registers.Pop()

	f.LDP("res+0(FP)", resPtr, bPtr)
	f.LDP("c+16(FP)", cPtr, n)
	f.MOVD(resPtr, outPtr)

	c := f.loadF31Consts(tmp, vreg(30), vreg(31))
	cV, muC := vreg(28), vreg(29)
	f.broadcastScalar(cPtr, tmp, cV, "broadcast c")
	f.VMUL_S4(c.mu, cV, muC, "muC = mu * c")

	f.loopBlocks(n, func(k int) {
		r, b := vgroup(0, k), vgroup(4, k)
		t0, t1 := vgroup(12, k), vgroup(16, k)
		f.ldP(resPtr, r)
		f.ldP(bPtr, b)
		f.montMulScalarF31(r, r, cV, muC, c.p, t0, t1, t1, t0)
		f.modAddF31(t0, r, b, c.p, t1)
		f.stP(t0, outPtr)
	})

	registers.Push(resPtr, bPtr, cPtr, n, outPtr, tmp)
	f.RET()
}

func (f *FFArm64) generateFoldPairsVecF31() {
	f.Comment("foldPairsVec(res, layer, twiddles, alpha *Element, n uint64)")
	f.Comment("res[j] = (layer[2j] + layer[2j+1]) / 2 + alpha * twiddles[j] * (layer[2j] - layer[2j+1])")
	f.Comment("n is the number of blocks of 4 res elements to process")
	registers := f.FnHeader("foldPairsVec", 0, 40)
	defer f.AssertCleanStack(0, 0)

	resPtr := registers.Pop()
	layerPtr := registers.Pop()
	twPtr := registers.Pop()
	alphaPtr := registers.Pop()
	n := registers.Pop()
	tmp := registers.Pop()

	f.LDP("res+0(FP)", resPtr, layerPtr)
	f.LDP("twiddles+16(FP)", twPtr, alphaPtr)
	f.MOVD("n+32(FP)", n)

	c := f.loadF31Consts(tmp, vreg(30), vreg(31))
	alphaV, muAlpha := vreg(28), vreg(29)
	one := vreg(27)
	f.broadcastScalar(alphaPtr, tmp, alphaV, "broadcast alpha")
	f.VMUL_S4(c.mu, alphaV, muAlpha, "muAlpha = mu * alpha")
	f.MOVD("$1", tmp)
	f.VDUP(tmp, one.S4(), "broadcast 1")

	f.loopBlocks(n, func(k int) {
		// p[i], q[i] = V(2i), V(2i+1): VLD2 deinterleaves the pairs.
		p := make([]arm64.VectorRegister, k)
		q := make([]arm64.VectorRegister, k)
		for i := range k {
			p[i], q[i] = vreg(2*i), vreg(2*i+1)
		}
		tw, s, t0 := vgroup(8, k), vgroup(12, k), vgroup(16, k)

		for i := range k {
			f.WriteLn(fmt.Sprintf("    VLD2.P 32(%s), [%s, %s]", layerPtr, p[i].S4(), q[i].S4()))
		}
		f.ldP(twPtr, tw)

		// s = p + q
		f.modAddF31(s, p, q, c.p, t0)
		// p = p - q
		f.modSubF31(p, p, q, c.p, t0)
		// q = s / 2 = (s + (s odd ? P : 0)) / 2: UHADD halves the 33-bit sum,
		// which is even when s is odd.
		for i := range k {
			f.WriteLn(fmt.Sprintf("    VCMTST %s, %s, %s // o = s odd ? all ones : 0", one.S4(), s[i].S4(), q[i].S4()))
		}
		for i := range k {
			f.VAND(q[i].B16(), c.p.B16(), q[i].B16(), "o = s odd ? P : 0")
		}
		for i := range k {
			f.WriteLn(fmt.Sprintf("    VUHADD %s, %s, %s // o = (s + o) / 2", q[i].S4(), s[i].S4(), q[i].S4()))
		}
		// p = p * twiddles * alpha
		f.montMulF31(p, p, tw, c.p, c.mu, t0, s, s, t0)
		f.montMulScalarF31(p, p, alphaV, muAlpha, c.p, t0, s, s, t0)
		// res = s / 2 + p
		f.modAddF31(t0, q, p, c.p, s)
		f.stP(t0, resPtr)
	})

	registers.Push(resPtr, layerPtr, twPtr, alphaPtr, n, tmp)
	f.RET()
}

func (f *FFArm64) generateBatchInvFwdVecF31() {
	f.Comment("batchInvFwdVec(acc, prefix, row, a, one *Element, n uint64)")
	f.Comment("for every lane k:")
	f.Comment("  prefix[k] = a[k] != 0 ? acc[k] : 0")
	f.Comment("  row[k]    = a[k] != 0 ? a[k] : one")
	f.Comment("  acc[k]    = acc[k] * row[k]")
	f.Comment("n is the number of blocks of 16 uint32 to process")
	f.Comment("row may be a: a is read before row is written")
	registers := f.FnHeader("batchInvFwdVec", 0, 48)
	defer f.AssertCleanStack(0, 0)

	accPtr := registers.Pop()
	prefixPtr := registers.Pop()
	rowPtr := registers.Pop()
	aPtr := registers.Pop()
	onePtr := registers.Pop()
	n := registers.Pop()
	accOut := registers.Pop()
	tmp := registers.Pop()

	f.LDP("acc+0(FP)", accPtr, prefixPtr)
	f.LDP("row+16(FP)", rowPtr, aPtr)
	f.LDP("one+32(FP)", onePtr, n)
	f.MOVD(accPtr, accOut)

	c := f.loadF31Consts(tmp, vreg(30), vreg(31))
	one := vreg(29)
	f.broadcastScalar(onePtr, tmp, one, "broadcast one")

	f.loop4Blocks(n, func(k int) {
		acc, a, nz := vgroup(0, k), vgroup(4, k), vgroup(8, k)
		t0, t1 := vgroup(12, k), vgroup(16, k)
		f.ldP(aPtr, a)
		f.ldP(accPtr, acc)
		for i := range k {
			f.WriteLn(fmt.Sprintf("    VCMTST %s, %s, %s // nz = a != 0", a[i].S4(), a[i].S4(), nz[i].S4()))
		}
		for i := range k {
			f.VAND(acc[i].B16(), nz[i].B16(), t0[i].B16(), "prefix = nz ? acc : 0")
		}
		f.stP(t0, prefixPtr)
		for i := range k {
			// BIF a, one, nz: insert one into a where nz is false
			f.WriteLn(fmt.Sprintf("    VBIF %s, %s, %s // row = nz ? a : one", nz[i].B16(), one.B16(), a[i].B16()))
		}
		f.stP(a, rowPtr)
		f.montMulF31(acc, acc, a, c.p, c.mu, t0, t1, t1, t0)
		f.stP(acc, accOut)
	})

	registers.Push(accPtr, prefixPtr, rowPtr, aPtr, onePtr, n, accOut, tmp)
	f.RET()
}

func (f *FFArm64) generateBatchInvBwdVecF31() {
	f.Comment("batchInvBwdVec(acc, res, prefix, row, one *Element, n uint64)")
	f.Comment("for every lane k:")
	f.Comment("  res[k] = acc[k] * prefix[k]")
	f.Comment("  acc[k] = acc[k] * (row[k] != 0 ? row[k] : one)")
	f.Comment("n is the number of blocks of 16 uint32 to process")
	f.Comment("row and prefix may each be res: both are read before res is written")
	registers := f.FnHeader("batchInvBwdVec", 0, 48)
	defer f.AssertCleanStack(0, 0)

	accPtr := registers.Pop()
	resPtr := registers.Pop()
	prefixPtr := registers.Pop()
	rowPtr := registers.Pop()
	onePtr := registers.Pop()
	n := registers.Pop()
	accOut := registers.Pop()
	tmp := registers.Pop()

	f.LDP("acc+0(FP)", accPtr, resPtr)
	f.LDP("prefix+16(FP)", prefixPtr, rowPtr)
	f.LDP("one+32(FP)", onePtr, n)
	f.MOVD(accPtr, accOut)

	c := f.loadF31Consts(tmp, vreg(30), vreg(31))
	one := vreg(29)
	f.broadcastScalar(onePtr, tmp, one, "broadcast one")

	f.loop4Blocks(n, func(k int) {
		acc, pre, row := vgroup(0, k), vgroup(4, k), vgroup(8, k)
		t0, t1 := vgroup(12, k), vgroup(16, k)
		// row and prefix may be res: both are loaded before res is stored.
		f.ldP(rowPtr, row)
		f.ldP(prefixPtr, pre)
		f.ldP(accPtr, acc)
		for i := range k {
			f.WriteLn(fmt.Sprintf("    VCMTST %s, %s, %s // nz = row != 0", row[i].S4(), row[i].S4(), t0[i].S4()))
		}
		for i := range k {
			f.WriteLn(fmt.Sprintf("    VBIF %s, %s, %s // row = nz ? row : one", t0[i].B16(), one.B16(), row[i].B16()))
		}
		f.montMulF31(pre, acc, pre, c.p, c.mu, t0, t1, t1, t0)
		f.stP(pre, resPtr)
		f.montMulF31(acc, acc, row, c.p, c.mu, t0, t1, t1, t0)
		f.stP(acc, accOut)
	})

	registers.Push(accPtr, resPtr, prefixPtr, rowPtr, onePtr, n, accOut, tmp)
	f.RET()
}
