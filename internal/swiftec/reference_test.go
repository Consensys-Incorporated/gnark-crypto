package swiftec_test

import (
	"fmt"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/secp256k1"
	"github.com/consensys/gnark-crypto/ecc/secp256r1"
)

// The coordinates come from decoding independently expanded SHA-256 XMD
// output with Jchavezsaab/SwiftEC at 94834a6, normalizing the root sign to
// LexicographicallyLargest. They cover both branches of the conic construction.
func TestSwiftECReferenceVectors(t *testing.T) {
	t.Run("P256", func(t *testing.T) {
		for _, v := range []struct{ msg, x, y string }{
			{"", "7055fcca4ac2a58b0690488e9c892d61674b08459e94e96fdc5bed4403f2b308", "28c1e2f986bf0f4fcb6522341279536b67c30a36ad09ff11497b00ef46be09cb"},
			{"abc", "7fe3e6cfc309f64e98bc4dda2c95a60f35390ce8373fee8e8b638baef5679d02", "b4f903f3a6ffa32f1c98733848608f2c3d8a628b511a4c8c78917970bfa94d56"},
			{"SwiftEC", "74da30413f5648656f131acf7cfeb022314b7eb9567bc271fb2c5fa3ae8889e8", "73413265c88a51125b0c05b07a6903173eecb89faac965b2c9cd94a8359ac923"},
		} {
			p, err := secp256r1.HashToG1SwiftEC([]byte(v.msg), []byte("reference"))
			if err != nil || fmt.Sprintf("%x", p.X.Bytes()) != v.x || fmt.Sprintf("%x", p.Y.Bytes()) != v.y {
				t.Fatalf("unexpected coordinates for %q: %v, %v", v.msg, p, err)
			}
		}
	})
	t.Run("secp256k1", func(t *testing.T) {
		for _, v := range []struct{ msg, x, y string }{
			{"", "5effc6f0c0b820357a1e414f824011d48c792ca87725d6850dd9a73730f4b27e", "d96bc0c7207ec795cf2b122fa00e9f0b6d382dfd2c99c79fb71531c9a0c076aa"},
			{"abc", "abbd31a66adfb57176dcc599d01e0df2031d6dca1dca4fa4a98dbb56a58c7d8a", "6f805bfe68f2b0686ebc1e7a261285af846a71db3d66ccc6b5dbfdf33a50292e"},
			{"SwiftEC", "caa9b60b111fe131c8b02c987964750615456c8190d53cce8a17950499496b6c", "2af2a2973b249319797c8acdfabb4a1a90c9c1e8fa5429e39dd81a2c2708e08f"},
		} {
			p, err := secp256k1.HashToG1SwiftEC([]byte(v.msg), []byte("reference"))
			if err != nil || fmt.Sprintf("%x", p.X.Bytes()) != v.x || fmt.Sprintf("%x", p.Y.Bytes()) != v.y {
				t.Fatalf("unexpected coordinates for %q: %v, %v", v.msg, p, err)
			}
		}
	})
}
