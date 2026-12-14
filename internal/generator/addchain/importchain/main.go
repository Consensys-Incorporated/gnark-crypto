// Command importchain converts addition chains given as integer lists (one
// element per line, starting at 1 and ending at the exponent; the format used by
// https://additionchains.com) into the gob-encoded addchain.Program cache files
// read by the generator. The file name must be the exponent in hexadecimal.
//
//	go run ./internal/generator/addchain/importchain <dir-with-txt> internal/generator/addchain
//
// For each element the decomposition is chosen as: doubling when possible,
// otherwise the sum involving the most recent earlier element.
package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/mmcloughlin/addchain"
)

func main() {
	srcDir, dstDir := os.Args[1], os.Args[2]
	files, _ := filepath.Glob(filepath.Join(srcDir, "*.txt"))
	for _, f := range files {
		chain := readChain(f)
		n := chain[len(chain)-1]
		key := n.Text(16)
		if strings.TrimSuffix(filepath.Base(f), ".txt") != key {
			log.Fatalf("%s: last element %s does not match file name", f, key) // #nosec G706 -- developer tool, arguments come from the command line
		}
		p := toProgram(chain)
		// library-side check
		ev := p.Evaluate()
		if ev[len(ev)-1].Cmp(n) != 0 {
			log.Fatalf("%s: evaluate mismatch", f) // #nosec G706 -- developer tool
		}
		d, a := p.Count()
		out := filepath.Join(dstDir, key)
		w, err := os.Create(out) // #nosec G703 -- developer tool, destination directory is a command-line argument
		if err != nil {
			log.Fatal(err)
		}
		if err := gob.NewEncoder(w).Encode(p); err != nil {
			log.Fatal(err)
		}
		w.Close()
		fmt.Printf("%.16s… len=%d doubles=%d adds=%d\n", key, len(p), d, a)
	}
}

func readChain(f string) []*big.Int {
	fh, err := os.Open(f) // #nosec G703 -- developer tool, source directory is a command-line argument
	if err != nil {
		log.Fatal(err)
	}
	defer fh.Close()
	var chain []*big.Int
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		s := strings.TrimSpace(sc.Text())
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		v, ok := new(big.Int).SetString(s, 10)
		if !ok {
			log.Fatalf("%s: bad line %q", f, s) // #nosec G706 -- developer tool
		}
		chain = append(chain, v)
	}
	if len(chain) == 0 || chain[0].Cmp(big.NewInt(1)) != 0 {
		log.Fatalf("%s: chain must start at 1", f) // #nosec G706 -- developer tool
	}
	for k := 1; k < len(chain); k++ {
		if chain[k].Cmp(chain[k-1]) <= 0 {
			log.Fatalf("%s: not strictly increasing at %d", f, k) // #nosec G706 -- developer tool
		}
	}
	return chain
}

// toProgram picks, for each element, a decomposition c[k] = c[i] + c[j].
// Preference: doubling (i == j) > star step using c[k-1] > most recent operands.
func toProgram(chain []*big.Int) addchain.Program {
	idx := map[string]int{}
	for k, v := range chain {
		idx[v.String()] = k
	}
	var p addchain.Program
	tmp := new(big.Int)
	for k := 1; k < len(chain); k++ {
		target := chain[k]
		bestI, bestJ := -1, -1
		// try doubling
		if tmp.Lsh(chain[k-1], 1).Cmp(target) == 0 {
			bestI, bestJ = k-1, k-1
		} else if h, ok := idx[new(big.Int).Rsh(target, 1).String()]; ok && target.Bit(0) == 0 && h < k {
			bestI, bestJ = h, h
		} else {
			// scan i from most recent; j = target - c[i]
			for i := k - 1; i >= 0 && bestI < 0; i-- {
				tmp.Sub(target, chain[i])
				if tmp.Sign() <= 0 {
					continue
				}
				if j, ok := idx[tmp.String()]; ok && j < k {
					if j > i {
						i, j = j, i
					}
					bestI, bestJ = i, j
				}
			}
		}
		if bestI < 0 {
			log.Fatalf("element %d (%s…) is not a sum of two earlier elements", k, target.Text(16)[:12])
		}
		if _, err := p.Add(bestI, bestJ); err != nil {
			log.Fatal(err)
		}
	}
	return p
}
