// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TriePrefixScores1000FFI

func m23fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m23fp_runST(f func() int) int { return f() }

func m23fp_peekOr(idx int, arr []int) int {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0
}

func m23fp_poke(idx, val int, arr []int) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m23fp_insertWord(pos, wlen int, word []int, node, nextNode int, children, counts []int) int {
	if pos >= wlen {
		return nextNode
	}
	ch := m23fp_peekOr(pos, word)
	slot := node*8 + ch
	nxt := m23fp_peekOr(slot, children)
	if nxt == -1 {
		allocated := nextNode
		m23fp_poke(slot, allocated, children)
		m23fp_poke(allocated, 1, counts)
		return m23fp_insertWord(pos+1, wlen, word, allocated, nextNode+1, children, counts)
	}
	c := m23fp_peekOr(nxt, counts)
	m23fp_poke(nxt, c+1, counts)
	return m23fp_insertWord(pos+1, wlen, word, nxt, nextNode, children, counts)
}

func m23fp_scoreWord(pos, wlen int, word []int, node, acc int, children, counts []int) int {
	if pos >= wlen {
		return acc
	}
	ch := m23fp_peekOr(pos, word)
	nxt := m23fp_peekOr(node*8+ch, children)
	if nxt == -1 {
		return acc
	}
	c := m23fp_peekOr(nxt, counts)
	return m23fp_scoreWord(pos+1, wlen, word, nxt, acc+c, children, counts)
}

func m23fp_trieScores(words [][]int) int {
	return m23fp_runST(func() int {
		const maxNodes = 6000
		children := make([]int, maxNodes*8)
		for i := range children {
			children[i] = -1
		}
		counts := make([]int, maxNodes)
		nextNode := 1
		for _, w := range words {
			nextNode = m23fp_insertWord(0, len(w), w, 0, nextNode, children, counts)
		}
		acc := 0
		for _, w := range words {
			s := m23fp_scoreWord(0, len(w), w, 0, 0, children, counts)
			acc = m23fp_mod(acc*7+s, 1000003)
		}
		return acc
	})
}

func m23fp_mkWord(i int) []int {
	wlen := 4 + m23fp_mod(i, 5)
	w := make([]int, wlen)
	for j := 0; j < wlen; j++ {
		w[j] = m23fp_mod(i*(j+3)+j*5+1, 8)
	}
	return w
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		words := make([][]int, n)
		for i := 0; i < n; i++ {
			words[i] = m23fp_mkWord(i)
		}
		return func(count int) int {
			return m23fp_trieScores(words[:count])
		}
	}
}
