# Patch Guidelines: `gnark-crypto`

## Size and scope of a fix

- Address the root cause across every affected sibling (generated curves and fields, `G1`/`G2`, coordinate representations, `amd64`/`arm64`/`purego` implementations, and shared helpers) rather than patching only the single curve or call site from the reproducer.
- Keep the diff minimal and focused on the fix; avoid unrelated refactoring, renaming, or formatting churn in untouched files.
- Do not introduce new external module dependencies.

## Generated vs hand-written code

- Most files under `ecc/` and `field/` are generated from `internal/generator/` (entry point `internal/generator/main.go`; assembly generators under `internal/generator/field/asm/` and `internal/generator/tower/asm/`). Generated Go files usually carry a `// Code generated` header around line 4, while some generated `.s` files have no header; verify ownership against `internal/generator/` before editing.
- Hand-written files (such as `ecc/*/pairing.go`, `ecc/bn254/bn254.go`, `field/mamabear/element_amd64.s`, `field/mamabear/fft/kernel_amd64.{go,s}`, `fiat-shamir/`, `accumulator/merkletree/`, and `field/koalabear/vortex/`) are edited directly.
- When modifying templates or assembly generators under `internal/generator/`, the patch includes clean regenerated output with no unexpected diffs outside the intended fix.

## Code style and performance

- Changed Go files are `goimports`- and `gofmt`-clean (CI also checks `golangci-lint` per `.golangci.yml`).
- Preserve hot-path performance: avoid unnecessary heap allocations, use pointer receivers, and keep assembly and `purego` implementations semantically identical.
- Keep comments concise and sparse: explain invariants, edge cases, or non-obvious math ("why"), not what the code already says.

## Tests

- Include a deterministic regression test in the nearest `*_test.go` (or the corresponding test template under `internal/generator/` for generated code) that fails before the fix and passes after it.
- Cover relevant degenerate inputs and sibling paths (point at infinity, zero, modulus boundaries, receiver/argument aliasing, and `purego` vs assembly equivalence).
- The regression test passes under both default builds and `-tags=purego` for the affected package(s).

## Branch and commit message

- Base the patch against `master` as a clean single commit (splitting only if refactoring is strictly required).
- Use a Conventional Commits subject line (configured in `.gitlint`), preferably lowercase imperative with no trailing period, e.g.:
  `fix(ecc): reject non-canonical coordinates in SetBytes`
- Include a short commit body explaining the root cause and why the fix resolves it.
