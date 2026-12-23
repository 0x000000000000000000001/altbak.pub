// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DpWildcardMatch100FFICheatcode

type m13imp_pair struct {
	txt [100]int
	pat [66]int
}

func m13imp_wcMatch(t []int, p []int, b0, b1 []bool) bool {
	n := len(t)
	m := len(p)
	prev, curr := b0[:m+1], b1[:m+1]
	clear(prev)
	prev[0] = true
	for j := 1; j <= m && p[j-1] == 0; j++ {
		prev[j] = true
	}
	for i := 1; i <= n; i++ {
		curr[0] = false
		tc := t[i-1]
		for j := 1; j <= m; j++ {
			pc := p[j-1]
			if pc == 0 {
				curr[j] = prev[j] || curr[j-1]
			} else if pc == 1 || pc == tc {
				curr[j] = prev[j-1]
			} else {
				curr[j] = false
			}
		}
		prev, curr = curr, prev
	}
	return prev[m]
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		pairs := make([]m13imp_pair, n)
		for s := 0; s < n; s++ {
			for i := 0; i < 100; i++ {
				pairs[s].txt[i] = 2 + (i*3+s)%4
			}
			for j := 0; j < 66; j++ {
				if j == 65 || j%11 == 0 {
					pairs[s].pat[j] = 0
				} else if j%7 == 0 {
					pairs[s].pat[j] = 1
				} else {
					extra := 0
					if s%3 == 0 && j == 50 {
						extra = 1
					}
					pairs[s].pat[j] = 2 + (j*3+s+extra)%4
				}
			}
		}
		b0 := make([]bool, 67)
		b1 := make([]bool, 67)
		return func(count int) int {
			acc := 0
			for s := 0; s < count; s++ {
				acc *= 2
				if m13imp_wcMatch(pairs[s].txt[:], pairs[s].pat[:], b0, b1) {
					acc++
				}
			}
			return acc
		}
	}
}
