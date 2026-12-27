// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

//go:build (amd64 || arm64) && !purego

package fp

//go:noescape
func p256Mul(res, in1, in2 *Element)

//go:noescape
func p256Square(res, in *Element)
