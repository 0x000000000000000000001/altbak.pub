// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphWordLadderBfsFFI

import (
	"slices"
)

type m19fp_item struct {
	word string
	dist int
}

var m19fp_alphabet = [4]byte{'a', 'b', 'c', 'd'}

func m19fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m19fp_buildVocab(n int) []string {
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		if m19fp_mod(i*7+3, 10) < 7 || i == 0 || i == n-1 {
			c0 := m19fp_alphabet[m19fp_mod(i/64, 4)]
			c1 := m19fp_alphabet[m19fp_mod(i/16, 4)]
			c2 := m19fp_alphabet[m19fp_mod(i/4, 4)]
			c3 := m19fp_alphabet[m19fp_mod(i, 4)]
			out = append(out, string([]byte{c0, c1, c2, c3}))
		}
	}
	return out
}

func m19fp_neighbors(dict map[string]struct{}, word string) []string {
	var out []string
	for pos := 0; pos < 4; pos++ {
		pre := word[:pos]
		suf := word[pos+1:]
		orig := word[pos]
		for _, ch := range m19fp_alphabet {
			if ch == orig {
				continue
			}
			cand := pre + string(ch) + suf
			if _, ok := dict[cand]; ok {
				out = append(out, cand)
			}
		}
	}
	return out
}

func m19fp_bfsGo(dict map[string]struct{}, frontier []m19fp_item, dists map[string]int) map[string]int {
	if len(frontier) == 0 {
		return dists
	}
	var next []m19fp_item
	for _, it := range frontier {
		for _, nb := range m19fp_neighbors(dict, it.word) {
			if _, seen := dists[nb]; !seen {
				dists[nb] = it.dist + 1
				next = append(next, m19fp_item{word: nb, dist: it.dist + 1})
			}
		}
	}
	return m19fp_bfsGo(dict, next, dists)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		vocab := m19fp_buildVocab(n)
		return func(count int) int {
			nw := len(vocab)
			if count > 0 && count < nw {
				nw = count
			}
			dict := make(map[string]struct{}, nw)
			for i := 0; i < nw; i++ {
				dict[vocab[i]] = struct{}{}
			}
			dists := m19fp_bfsGo(dict, []m19fp_item{{word: "aaaa", dist: 0}}, map[string]int{"aaaa": 0})
			keys := make([]string, 0, len(dists))
			for k := range dists {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			total := 0
			for _, k := range keys {
				total = m19fp_mod(total*31+dists[k]+1, 1000003)
			}
			return total
		}
	}
}
