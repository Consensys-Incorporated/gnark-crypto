# Scanner image for https://github.com/Consensys-Incorporated/gnark-crypto
FROM golang:1.27-bookworm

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
ENV GOPROXY=off \
    GOSUMDB=off

# Required offline verification: default, signature, purego, and arm64 NEON via QEMU.
RUN go test -count=1 -short ./ecc/bn254 ./ecc/bn254/ecdsa ./field/koalabear ./fiat-shamir ./hash \
    && go test -count=1 -short -tags=purego ./field/koalabear \
    && GOARCH=arm64 go test -count=1 -short ./field/koalabear

CMD ["bash"]
