# Security Report Guidelines: `gnark-crypto`

## Layout and length

Keep the report concise (roughly one to two pages, plus the reproducer), using these sections in order:

1. `## Summary`
2. `## Problem Explanation and Root Cause`
3. `## Affected Surface and Non-Affected Siblings`
4. `## Minimal Reproducer`
5. `## Comparison with Specifications and Similar Frameworks` (optional, best-effort)
6. `## Suggested Fix and Tradeoffs`

## What every report should state

### Summary
- Two to four sentences stating what goes wrong, the expected behavior, and the observed effect.
- Commit SHA (or tagged release), Go version, and target architecture/build tags/CPU features relevant to the finding (e.g., `amd64`, AVX-512/IFMA, `arm64`, `386`, `-tags=purego`).

### Problem Explanation and Root Cause
- Exact repository-relative `file:line` references and symbol names. When a file is generated from `internal/generator/`, also name the originating template or generator file.
- The exact mathematical invariant, cryptographic property, or specification (RFC, EIP, paper) that is violated and why.
- The public API call path and any input or configuration preconditions.

### Affected Surface and Non-Affected Siblings
- List the affected packages/symbols and note which applicable siblings were **checked and confirmed unaffected**, which were **not checked**, and which architectures were **unavailable to execute** (label unexecuted assembly findings as static-only):
  - Curves (`bn254`, `bls12-381`, `bls12-377`, `bw6-761`, `bls24-317`, `bls24-315`, `bw6-633`, `secp256k1`, `secp256r1`, `grumpkin`, `stark-curve`, `twistededwards`, `bandersnatch`) and standalone fields (`koalabear`, `babybear`, `goldilocks`, `mamabear` [amd64-only asm]).
  - `G1` vs `G2`, Affine vs Jacobian vs Extended coordinates, compressed vs uncompressed serialization.
  - Assembly (`amd64` ADX/AVX-512/IFMA, `arm64` NEON, `386`) vs `-tags=purego`.
  - Sibling schemes (`kzg`, `shplonk`, `fflonk`, `pedersen`, `ecdsa`, `eddsa`).

### Minimal Reproducer
- Provide evidence appropriate to the claim: typically a minimal, self-contained Go test (`func TestRepro(t *testing.T)`) using public APIs and existing module dependencies, showing expected vs actual behavior (for example, an accepted forged proof/signature, a panic/OOM trace, a race detector log, or a differential mismatch against `-tags=purego`, `math/big`, or a test vector).

### Comparison with Specifications and Similar Frameworks (optional, best-effort)
- If known from relevant specifications (e.g., RFC 9380, EIP-196/197/2537/4844, FIPS 186; note that `gnark-crypto` EdDSA is cofactored with a caller-supplied hash, not RFC 8032 Ed25519) or comparable libraries (e.g., arkworks, blst, constantine, noble-curves, plonky3), briefly note how they handle the same case.
- Only include comparisons you are confident about; if uncertain or working offline without reference code, omit this section or state what could not be checked rather than guessing.

### Suggested Fix and Tradeoffs
- Brief explanation of the recommended fix and any performance, allocation, API, or serialization tradeoffs.

## Style

- Title format: `<package>: <concise summary of defect>` (e.g., `ecc/bn254: missing subgroup check in G2Affine.Unmarshal`).
- One report per root cause; list every affected curve or field in that report.
- Plain, factual, technical language; state precisely what the reproducer demonstrates and any preconditions required.
