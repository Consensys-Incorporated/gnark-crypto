package ecc

import (
	"crypto/ecdh"
	"encoding/binary"
	"fmt"
	"math/big"

	"github.com/consensys/gnark-crypto/internal/generator/config"
)

type p384Entry struct{ X, Y [6]uint64 }

func p384Table(conf config.Curve) ([][]p384Entry, error) {
	const width = 6
	const rows = 384/width + 1
	const columns = 1 << (width - 1)
	table := make([][]p384Entry, rows)
	words := func(buf []byte) (out [6]uint64) {
		var x big.Int
		x.SetBytes(buf)
		v := conf.Fp.ToMont(x)
		var encoded [48]byte
		v.FillBytes(encoded[:])
		for i := range out {
			out[i] = binary.BigEndian.Uint64(encoded[(5-i)*8:])
		}
		return
	}
	for i := range table {
		table[i] = make([]p384Entry, columns)
		for j := range table[i] {
			k := big.NewInt(int64(j + 1))
			k.Lsh(k, width*uint(i)).Mod(k, conf.Fr.ModulusBig)
			var buf [48]byte
			key, err := ecdh.P384().NewPrivateKey(k.FillBytes(buf[:]))
			if err != nil {
				return nil, fmt.Errorf("P-384 row %d entry %d: %w", i, j, err)
			}
			point := key.PublicKey().Bytes()
			table[i][j] = p384Entry{words(point[1:49]), words(point[49:])}
		}
	}
	return table, nil
}
