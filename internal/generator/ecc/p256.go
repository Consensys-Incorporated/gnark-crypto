package ecc

import (
	"crypto/elliptic"
	"encoding/binary"
	"math/big"

	"github.com/consensys/gnark-crypto/internal/generator/config"
)

type p256TableData struct {
	Order [4]uint64
	Rows  [43][32]struct{ X, Y [4]uint64 }
}

func p256GeneratorTable(conf config.Curve) p256TableData {
	words := func(x big.Int) (out [4]uint64) {
		var buf [32]byte
		x.FillBytes(buf[:])
		for i := range out {
			out[i] = binary.BigEndian.Uint64(buf[24-8*i:])
		}
		return
	}
	curve := elliptic.P256()
	params := curve.Params()
	table := p256TableData{Order: words(*params.N)}
	x, y := params.Gx, params.Gy
	for i := range table.Rows {
		dx, dy := curve.Double(x, y)
		px, py := x, y
		for j := range table.Rows[i] {
			table.Rows[i][j].X = words(conf.Fp.ToMont(*px))
			table.Rows[i][j].Y = words(conf.Fp.ToMont(*py))
			px, py = curve.Add(px, py, dx, dy)
		}
		x, y = dx, dy
		for range 5 {
			x, y = curve.Double(x, y)
		}
	}
	return table
}
