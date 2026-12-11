# Threat Model: `gnark-crypto`

## What this project does and where untrusted input enters

`gnark-crypto` is a Go library providing finite-field arithmetic, elliptic curves and pairings, algebraic hash functions, signatures, Fiat-Shamir transcripts, and polynomial commitment schemes. It runs on host machines (servers, provers, verifiers, blockchain nodes) and exposes Go library APIs with no network listener or CLI.

### Trust boundaries and decoding contracts

| API / entry point | Input trust | Built-in validation | Notes |
|---|---|---|---|
| `Element.SetBytes`, `Element.Unmarshal`, `Element.SetBigInt` | General | Reduces modulo $q$ (no error) | Reduction is by design; not a canonical check. |
| `Element.SetBytesCanonical` | Untrusted | Rejects values $\ge q$ | Required where encoding uniqueness matters. |
| `G1Affine`/`G2Affine` `SetBytes`, `Unmarshal`, `Decode` | Untrusted | Canonical coordinates + on-curve + prime-order subgroup | Standard verifier-facing point decoding. |
| `NewDecoder(..., NoSubgroupChecks())` | Trusted only | Skips subgroup check | Explicit caller opt-in. |
| `UnsafeReadFrom` (`kzg`, `shplonk`, `fflonk`, `pedersen`) & unexported `unsafe*` | Trusted only | Skips validation | For caller-generated local keys/SRS. |
| Per-curve `ecdsa`/`eddsa` `PublicKey`/`Signature.SetBytes` & `Verify` | Untrusted | Format + curve/signature checks | `signature/{ecdsa,eddsa}` are factories; per-curve packages verify. |
| `kzg`, `shplonk`, `fflonk`, `pedersen`, `permutation` `Verify` | Untrusted proofs/openings; trusted SRS/VK | Scheme verification | `iop` provides polynomial ops, not standalone proof verification. |
| `mpcsetup` ceremony verification | Untrusted contributor transcripts | Proof-of-knowledge & consistency | Trusted final SRS after ceremony completes. |
| `hash`, `mimc`, `poseidon2`, `hash_to_curve`, `fiat-shamir` | Untrusted messages/elements | Domain/input handling | See `hash/doc.go` and `fiat-shamir/transcript.go` caller contracts. |

Trusted caller-generated artifacts (final SRS, proving keys, precomputed tables, secret keys) are lower priority than verifier-facing untrusted inputs, though defense-in-depth bounds checks on malformed serialized bytes are still valued.

## Security properties and high-value attack classes

1. **Algorithmic correctness:** No degenerate or edge-case inputs where field, extension, curve, pairing, MSM, FFT, hash, or protocol arithmetic produces wrong output:
   - Point at infinity, `0`, `1`, `p-1`, cofactor/small-order points, twist/subgroup boundaries.
   - Pointer aliasing where receiver equals an operand (`a.Mul(&a, &b)`, `a.Add(&a, &a)`).
   - Montgomery carry/borrow overflow, incomplete reduction, SIMD tail handling (lengths not a multiple of vector width), lazy-reduction headroom overflow (e.g., MamaBear's 3-bit headroom with radix $2^{52}$), `utils/unsafe` casts.
   - Semantic equivalence across `amd64` (ADX, AVX-512, IFMA), `arm64` (NEON), `386`, and `-tags=purego`.
2. **Protocol and verifier soundness & completeness:**
   - **KZG / SHPLONK / FFLONK:** transcript binding of all digests, points, claimed values, and `dataTranscript`; empty or mismatched slice lengths; duplicate evaluation points; point-at-infinity commitment or quotient.
   - **Pedersen:** verification equations and `BatchVerifyMultiVk` (note: `combinationCoeff` is caller-supplied).
   - **Subgroup checks:** soundness of batched `IsInSubGroupBatchG1`/`IsInSubGroupBatchG2`; twisted Edwards small-order points.
   - **Scalar mul & MSM:** GLV/endomorphism decomposition, `JointScalarMultiplication` with $P = \pm Q$ or zero scalars, batch-affine doubling/inverse collisions, batch inversion with zero.
   - **Hash-to-curve:** SSWU/SvdW exceptional inputs, isogeny evaluation, cofactor clearing, DST length $> 255$ bytes.
   - **MPC setup:** proof-of-knowledge binding to previous contribution, identity/zero contributions, G1/G2 consistency.
   - **Merkle tree (`accumulator/merkletree`):** leaf/node domain separation, odd-leaf duplication, proof index and length validation.
   - **Signatures (`ecc/*/ecdsa`, `ecc/*/twistededwards/eddsa`, `bandersnatch/eddsa`):** nonce/key handling, curve/subgroup checks, forgery, unintended malleability.
3. **Input validation (defense in depth):** Verifier-facing decoders must enforce canonical, on-curve, and subgroup checks wherever soundness requires them, and avoid panics/OOM on malformed untrusted serialized bytes.
4. **Cryptographic security levels:** Flag unintended security-level regressions or broken parameter sets beyond documented tradeoffs (e.g., weak Fiat-Shamir challenge width/domain separation, wrong Poseidon2 round counts/constants/MDS/S-box vs spec, weak Ring-SIS lattice parameters, broken batching).
5. **Concurrency safety:** No data races or shared-state corruption in caches, pools (`utils/pool.go`, `field/pool`), or parallel workers (`multiexp`, `fft`, `parallel`).

## Components, ownership, and differential oracles

- **Highest priority:**
  - `ecc/{bn254,bls12-381,bls12-377,bw6-761,bls24-317,bls24-315,bw6-633,secp256k1,secp256r1,grumpkin,stark-curve}` (fields, towers, asm, curve ops, pairings, MSM, hash-to-curve, serialization, KZG/SHPLONK/FFLONK/Pedersen/MPC setup, twisted Edwards & Bandersnatch)
  - `field/{koalabear,babybear,goldilocks}` (F31/F64 arithmetic, SIMD asm, FFT, Poseidon2, Ring-SIS, IOP; plus experimental `field/koalabear/vortex`)
  - `field/mamabear` (49-bit prime $2^{49}-2^{34}+1$, Montgomery radix $2^{52}$; hand-written `amd64` AVX-512IFMA kernels, no `arm64` asm)
  - `signature/{ecdsa,eddsa}`, `hash/`, `fiat-shamir/`, `accumulator/merkletree/`, `algebra/{eisenstein,lattice}`
- **Generated vs hand-written ownership:**
  - Most of `ecc/` and `field/` is generated from `internal/generator/` (entry: `internal/generator/main.go`, assembly generators under `internal/generator/field/asm/` and `internal/generator/tower/asm/`). Generated Go files usually carry a `// Code generated` header around line 4, while some generated `.s` files (e.g. `field/koalabear/poseidon2/poseidon2_arm64.s`) have no header — verify ownership against `internal/generator/`.
  - Key **hand-written** files (single sites with weaker cross-curve coverage): `ecc/*/pairing.go`, `ecc/bn254/bn254.go`, `field/koalabear/vortex/`, `field/mamabear/element_amd64.s`, `field/mamabear/fft/kernel_amd64.{go,s}`, `fiat-shamir/`, `accumulator/merkletree/`.
- **Differential oracles:** compare assembly against `-tags=purego`, `math/big`, and `field/mamabear/asm_oracle_amd64_test.go`.
- **Lowest priority / out of scope:** `*_test.go` (unless a test bug masks a real library defect), `internal/hashtesting/`, benchmarks.

## How to exercise it (offline 2-CPU / 8-GB VM)

| Execution path | Command | Scanner VM availability |
|---|---|---|
| Default `amd64` (ADX/BMI2 if host has it) | `go test -short ./ecc/bn254/...` | Available |
| Pure Go oracle | `go test -short -tags=purego ./ecc/bn254/...` | Available |
| AVX-512 / IFMA SIMD (`koalabear`, `babybear`, `mamabear`) | Check `grep -o 'avx512[a-z0-9]*' /proc/cpuinfo \| sort -u` and `go test -v -run TestAVX512IFMADispatch ./field/mamabear` | Depends on host CPU; if absent, tests silently run pure-Go fallback twice |
| `arm64` NEON assembly (via QEMU) | `GOARCH=arm64 go test -short ./field/koalabear/...` | Available via `qemu-aarch64-static` (`go_linux_arm64_exec`) |
| 32-bit `386` (CI covers `bn254`, `goldilocks`, `koalabear`, `babybear`) | `GOARCH=386 go test -short ./ecc/bn254/...` | Available |
| Race detector | `go test -race -short -p 1 -timeout 10m ./ecc/bn254/...` | Available (use `-p 1` on 8 GB RAM) |

Use `-p 1` and an explicit `-timeout` for heavy packages (`bw6-761`, `bls24-*`, `-race`). Label any finding in an unexecuted CPU path (e.g., AVX-512IFMA on a non-IFMA host) as static-only / not executed.

## Severity rubric

Precedence: flaws in explicitly experimental packages (`field/koalabear/vortex`, documented not production-ready) are capped at **Medium** unless the root cause lives in a shared production primitive.

- **Critical:**
  - Forgery of a production signature, KZG/SHPLONK/FFLONK/Pedersen proof/opening, or `mpcsetup` verification.
  - Missing subgroup, on-curve, or canonical check in a standard (non-`NoSubgroupChecks`, non-`UnsafeReadFrom`) verifier-facing decoder or verifier enabling forgery, invalid-curve attack, or key recovery.
  - Field, curve, pairing, or hash arithmetic defect directly enabling proof/signature forgery or secret key recovery.
  - Catastrophic cryptographic break of a production scheme or parameter set not listed under known tradeoffs below.
- **High:**
  - Wrong arithmetic, curve, pairing, hash, or FFT output on valid or degenerate inputs (infinity, aliasing, overflow, asm vs `purego` divergence).
  - Completeness bug rejecting valid signatures, proofs, or commitments.
  - Unintended malleability or non-canonical acceptance where the protocol/spec requires rejection.
  - Data race corrupting cryptographic outputs.
  - Significant unintended security-level degradation (weak Fiat-Shamir challenge width/binding, broken batching, wrong hash or Ring-SIS parameters).
- **Medium:**
  - Panic, OOM, or excessive allocation on malformed attacker-supplied bytes in verifier-facing deserialization (`SetBytes`/`Unmarshal`/`Decode`).
  - Missing defense-in-depth input validation that does not directly yield forgery or wrong acceptance.
  - Soundness or correctness flaws confined to explicitly experimental packages (`field/koalabear/vortex`) or deprecated compatibility wrappers.
- **Low:**
  - Panic or poor error handling on malformed serialized bytes in trusted/caller-generated artifacts (final SRS, proving keys, precomputed tables).
  - Minor spec deviations with no security impact.
  - Issues reachable only via explicit opt-out APIs (`NoSubgroupChecks()`, `UnsafeReadFrom`, unexported `unsafe*`) or invalid manual construction of internal state.

## Known tradeoffs and anything to leave alone

- **No constant-time or side-channel guarantees:** `gnark-crypto` does not claim constant-time execution or resistance to timing, cache, power, or microarchitectural side-channels. Do not report side-channel findings unless a fix is trivial with zero average-case performance or complexity cost, or secret material leaks directly via API return values/errors.
- **Reducing field decoders:** `Element.SetBytes`, `Element.Unmarshal`, and `Element.SetBigInt` reduce modulo $q$ by design. Report only when a verifier-facing path (proof, signature, public key decoding) calls a reducing decoder where canonical encoding is required.
- **Documented signature behavior:**
  - ECDSA rejects high-$s$ signatures by design (`ecc/*/ecdsa`).
  - ECDSA with `hFunc == nil` truncates the message to field size as documented.
  - EdDSA verification is cofactored (`twistededwards/eddsa`) and uses a caller-supplied hash (it is not RFC 8032 Ed25519).
- **Documented hash & transcript caller contracts:**
  - MiMC's length-extension property and byte-hasher zero-padding are documented in `hash/doc.go`.
  - `fiat-shamir` hashes `H(name || prev || bound values)` without internal length framing between bound values (documented in `fiat-shamir/transcript.go`); callers must provide fixed-length or domain-separated bindings.
- **Known curve security estimates:**
  - **BN254:** Retained for Ethereum EVM precompile compatibility (EIP-196/197) despite tighter concrete bounds — [ePrint 2026/2831](https://eprint.iacr.org/2026/2831) gives a conditional Special Tower NFS scalar-instruction cost estimate around $2^{95.4}$, and [CurveSmash](https://www.yukon.org/curvesmash) places it below 80 bits under its separate benchmark normalization. Do not report generically that BN254 is below 128 or 100 bits unless an implementation flaw or new attack degrades it further.
  - **BLS12-381:** [ePrint 2026/2831](https://eprint.iacr.org/2026/2831) gives a conditional scalar-instruction estimate around $2^{120.4}$. Do not report this known margin as a new vulnerability.
- **Explicitly unchecked APIs:** `NoSubgroupChecks()`, `UnsafeReadFrom`, and unexported `unsafe*` behave as documented.
- **Memory zeroization & RNG:** Go GC / non-zeroized secret memory and Go's `crypto/rand` quality are out of scope.
