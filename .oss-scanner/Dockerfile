# check=skip=FromPlatformFlagConstDisallowed
# Scanner image for https://github.com/Consensys-Incorporated/gnark-crypto
# Pinned to linux/amd64 (the constant --platform lint rule is skipped above on purpose): the warm
# layer executes GOARCH=386 test binaries natively, and the AVX-512IFMA guidance in AGENTS.md
# assumes an amd64 host. The golang:1.27 tag floats within 1.27.x.
FROM --platform=linux/amd64 golang:1.27-bookworm

# GOTOOLCHAIN=local keeps the scan offline (no toolchain downloads). When go.mod's `go` directive
# moves past 1.27, bump the base image tag above, otherwise every go command fails the version check.
ENV DEBIAN_FRONTEND=noninteractive \
    GOTOOLCHAIN=local

# Install qemu-user-static so GOARCH=arm64 NEON assembly tests execute on x86_64 scanner VMs.
RUN apt-get update && apt-get install -y --no-install-recommends \
      qemu-user-static \
    && rm -rf /var/lib/apt/lists/* \
    && printf '#!/bin/sh\nexec qemu-aarch64-static "$@"\n' > /usr/local/bin/go_linux_arm64_exec \
    && chmod +x /usr/local/bin/go_linux_arm64_exec

# Scanner contract: the repository checkout lives at /src.
COPY . /src
WORKDIR /src

# Download all Go modules and compile pinned Go tools while network access is available.
# golangci-lint is NOT preinstalled: it is not a go.mod tool dependency, so linting is unavailable offline.
RUN go mod download && go mod verify \
    && go tool goimports -l ./fiat-shamir >/dev/null \
    && go build -o /dev/null github.com/klauspost/asmfmt/cmd/asmfmt

# Warm Go build cache across default, purego, arm64 (NEON), 386, and race builds.
RUN go build ./... \
    && go test -short -run '^$' ./ecc/bn254/... ./ecc/bls12-381/... ./field/... ./fiat-shamir/... ./hash/... ./accumulator/... \
    && go test -short -tags=purego -run '^$' ./ecc/bn254/... ./field/... \
    && GOARCH=arm64 go test -short -run '^$' ./field/koalabear/... ./ecc/bn254/... \
    && GOARCH=386 go test -short -run '^$' ./ecc/bn254/... ./field/koalabear \
    && go test -race -short -run '^$' ./ecc/bn254/... ./field/koalabear/... ./fiat-shamir/...

# The scan runs offline. Fail fast instead of waiting on network lookups.
# GOPROXY=off is sufficient here: unlike gnark, nothing runs `go run pkg@version` offline, and
# every dependency was fetched by `go mod download` above.
ENV GOPROXY=off \
    GOSUMDB=off

# Offline verification: default, signature, purego, and arm64 NEON via QEMU. Failures are logged as
# WARNING instead of aborting the build (as in the scanner's template Dockerfile), so a flaky or slow
# emulated test cannot block scanning; each command runs independently of the others.
# The arm64 run lists the three packages that hold NEON kernels (element_arm64.s,
# poseidon2/poseidon2_arm64.s, extensions/ext_arm64.s). It skips vortex and fft,
# which add ~2 minutes under QEMU.
RUN go test -count=1 -short ./ecc/bn254 ./ecc/bn254/ecdsa ./field/koalabear ./fiat-shamir ./hash \
      || echo "WARNING: default-build tests reported failures"; \
    go test -count=1 -short -tags=purego ./field/koalabear \
      || echo "WARNING: purego tests reported failures"; \
    GOARCH=arm64 go test -count=1 -short ./field/koalabear ./field/koalabear/poseidon2 ./field/koalabear/extensions \
      || echo "WARNING: arm64 (QEMU) tests reported failures"

CMD ["bash"]
