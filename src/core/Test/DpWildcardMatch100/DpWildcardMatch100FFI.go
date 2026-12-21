// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DpWildcardMatch100FFI

type m13fp_pair struct {
	txt []int
	pat []int
}

func m13fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m13fp_at(xs []int, idx int) int {
	if idx < 0 || idx >= len(xs) {
		return -1
	}
	return xs[idx]
}

func m13fp_peekBool(idx int, arr []bool) bool {
	if idx < 0 || idx >= len(arr) {
		return false
	}
	return arr[idx]
}

func m13fp_mkPair(seed int) m13fp_pair {
	txt := make([]int, 100)
	for i := 0; i < 100; i++ {
		txt[i] = 2 + m13fp_mod(i*3+seed, 4)
	}
	pat := make([]int, 66)
	for j := 0; j < 66; j++ {
		if j == 65 || m13fp_mod(j, 11) == 0 {
			pat[j] = 0
		} else if m13fp_mod(j, 7) == 0 {
			pat[j] = 1
		} else {
			extra := 0
			if m13fp_mod(seed, 3) == 0 && j == 50 {
				extra = 1
			}
			pat[j] = 2 + m13fp_mod(j*3+seed+extra, 4)
		}
	}
	return m13fp_pair{txt: txt, pat: pat}
}

func m13fp_initStars(j, m int, pat []int, prev []bool) {
	if j > m {
		return
	}
	if m13fp_at(pat, j-1) == 0 {
		prev[j] = true
		m13fp_initStars(j+1, m, pat, prev)
	}
}

func m13fp_colLoop(j, m, tc int, pat []int, prev, curr []bool) {
	if j > m {
		return
	}
	pc := m13fp_at(pat, j-1)
	var ok bool
	if pc == 0 {
		ok = m13fp_peekBool(j, prev) || m13fp_peekBool(j-1, curr)
	} else if pc == 1 || pc == tc {
		ok = m13fp_peekBool(j-1, prev)
	}
	curr[j] = ok
	m13fp_colLoop(j+1, m, tc, pat, prev, curr)
}

func m13fp_rowLoop(i, n, m int, text, pat []int, prev, curr []bool) bool {
	if i > n {
		return m13fp_peekBool(m, prev)
	}
	tc := m13fp_at(text, i-1)
	curr[0] = false
	m13fp_colLoop(1, m, tc, pat, prev, curr)
	return m13fp_rowLoop(i+1, n, m, text, pat, curr, prev)
}

func m13fp_wildcardMatch(text, pat []int) bool {
	n := len(text)
	m := len(pat)
	prev := make([]bool, m+1)
	curr := make([]bool, m+1)
	prev[0] = true
	m13fp_initStars(1, m, pat, prev)
	return m13fp_rowLoop(1, n, m, text, pat, prev, curr)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		pairs := make([]m13fp_pair, n)
		for s := 0; s < n; s++ {
			pairs[s] = m13fp_mkPair(s)
		}
		return func(count int) int {
			acc := 0
			for s := 0; s < count; s++ {
				bit := 0
				if m13fp_wildcardMatch(pairs[s].txt, pairs[s].pat) {
					bit = 1
				}
				acc = acc*2 + bit
			}
			return acc
		}
	}
}
