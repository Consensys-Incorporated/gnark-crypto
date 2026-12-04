package bls12381

import "testing"

func checkDST[P any](t *testing.T, f func([]byte, []byte) (P, error)) {
	t.Helper()
	for _, dst := range [][]byte{nil, {}, {0}, make([]byte, 255), make([]byte, 256)} {
		_, err := f(nil, dst)
		if wantError := len(dst) == 0 || len(dst) > 255; (err != nil) != wantError {
			t.Errorf("DST length %d: error = %v, want error %v", len(dst), err, wantError)
		}
	}
}
func TestHashDST(t *testing.T) {
	checkDST(t, HashToG1)
	checkDST(t, EncodeToG1)
	checkDST(t, HashToG2)
	checkDST(t, EncodeToG2)
}
