// Copyright 2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package fr

// Mul sets z = x*y.
func (z *Element) Mul(x, y *Element) *Element { p384Mul(z, x, y); return z }

// Square sets z = x².
func (z *Element) Square(x *Element) *Element { p384Square(z, x); return z }

// Add sets z = x+y.
func (z *Element) Add(x, y *Element) *Element { p384Add(z, x, y); return z }

// Double sets z = 2*x.
func (z *Element) Double(x *Element) *Element { p384Add(z, x, x); return z }

// Sub sets z = x-y.
func (z *Element) Sub(x, y *Element) *Element { p384Sub(z, x, y); return z }

// Neg sets z = -x.
func (z *Element) Neg(x *Element) *Element { p384Sub(z, &Element{}, x); return z }
