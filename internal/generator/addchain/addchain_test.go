package addchain

import (
	"math/big"
	"sync"
	"testing"
)

func TestGetAddChainConcurrent(t *testing.T) {
	// Start with an empty cache and keep generated files out of the source tree.
	once.Do(initCache)
	dir, cache := addChainDir, mAddchains
	t.Cleanup(func() {
		addChainDir, mAddchains = dir, cache
	})
	addChainDir = t.TempDir()
	mAddchains = make(map[string]*AddChainData)

	inputs := []int64{17, 19, 17, 19}
	results := make([]*AddChainData, len(inputs))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, n := range inputs {
		wg.Go(func() {
			<-start
			results[i] = GetAddChain(big.NewInt(n))
		})
	}
	close(start)
	wg.Wait()

	for i, n := range inputs {
		if results[i].N != big.NewInt(n).Text(16) {
			t.Errorf("GetAddChain(%d) returned the chain for 0x%s", n, results[i].N)
		}
		if results[i] != GetAddChain(big.NewInt(n)) {
			t.Errorf("GetAddChain(%d) returned a different instance than the cached chain", n)
		}
	}
}
