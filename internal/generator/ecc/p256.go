package ecc

import (
	"crypto/ecdh"
	"encoding/binary"
	"fmt"
	"math/big"

	"github.com/consensys/gnark-crypto/internal/generator/config"
)

type p256TableData struct {
	Order [4]uint64
	Rows  [43][32]struct{ X, Y [4]uint64 }
}

func p256GeneratorTable(conf config.Curve) (p256TableData, error) {
	words := func(x big.Int) (out [4]uint64) {
		var buf [32]byte
		x.FillBytes(buf[:])
		for i := range out {
			out[i] = binary.BigEndian.Uint64(buf[24-8*i:])
		}
		return
	}
	order := conf.Fr.ModulusBig
	table := p256TableData{Order: words(*order)}
	var scalar, x, y big.Int
	var buf [32]byte
	for i := range table.Rows {
		for j := range table.Rows[i] {
			scalar.SetInt64(int64(2*j + 1))
			scalar.Lsh(&scalar, uint(6*i)).Mod(&scalar, order)
			key, err := ecdh.P256().NewPrivateKey(scalar.FillBytes(buf[:]))
			if err != nil {
				return table, fmt.Errorf("P-256 generator table [%d][%d]: %w", i, j, err)
			}
			point := key.PublicKey().Bytes() // SEC 1 uncompressed: 0x04 || x || y.
			table.Rows[i][j].X = words(conf.Fp.ToMont(*x.SetBytes(point[1:33])))
			table.Rows[i][j].Y = words(conf.Fp.ToMont(*y.SetBytes(point[33:])))
		}
	}
	return table, nil
}
