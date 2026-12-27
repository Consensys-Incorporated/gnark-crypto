// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fp

// Add sets z = x+y.
func (z *Element) Add(x, y *Element) *Element { p384Add(z, x, y); return z }

// Double sets z = 2*x.
func (z *Element) Double(x *Element) *Element { p384Add(z, x, x); return z }

// Sub sets z = x-y.
func (z *Element) Sub(x, y *Element) *Element { p384Sub(z, x, y); return z }

// Neg sets z = -x.
func (z *Element) Neg(x *Element) *Element { p384Sub(z, &Element{}, x); return z }
