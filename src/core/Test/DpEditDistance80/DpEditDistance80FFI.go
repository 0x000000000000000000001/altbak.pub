// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DpEditDistance80FFI

func m11fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m11fp_peekOr(idx int, arr []int) int {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return arr[idx]
}

func m11fp_min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func m11fp_mkCodes(seed, length int) []int {
	out := make([]int, length)
	for i := 0; i < length; i++ {
		out[i] = 97 + m11fp_mod(i*seed+7, 13)
	}
	return out
}

func m11fp_innerLoop(j, n, ca int, b, prev, curr []int) {
	if j > n {
		return
	}
	cb := m11fp_peekOr(j-1, b)
	diag := m11fp_peekOr(j-1, prev)
	up := m11fp_peekOr(j, prev)
	left := m11fp_peekOr(j-1, curr)
	cost := diag
	if ca != cb {
		cost = 1 + m11fp_min(diag, m11fp_min(up, left))
	}
	curr[j] = cost
	m11fp_innerLoop(j+1, n, ca, b, prev, curr)
}

func m11fp_outerLoop(i, m, n int, a, b, prev, curr []int) int {
	if i > m {
		return m11fp_peekOr(n, prev)
	}
	ca := m11fp_peekOr(i-1, a)
	curr[0] = i
	m11fp_innerLoop(1, n, ca, b, prev, curr)
	return m11fp_outerLoop(i+1, m, n, a, b, curr, prev)
}

func m11fp_editDistance(a, b []int) int {
	m := len(a)
	n := len(b)
	prev := make([]int, n+1)
	for j := 0; j <= n; j++ {
		prev[j] = j
	}
	curr := make([]int, n+1)
	return m11fp_outerLoop(1, m, n, a, b, prev, curr)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		a := m11fp_mkCodes(5, n)
		b := m11fp_mkCodes(9, n)
		c := m11fp_mkCodes(11, n)
		return func(count int) int {
			sa := a[:count]
			sb := b[:count]
			sc := c[:count]
			d1 := m11fp_editDistance(sa, sb)
			d2 := m11fp_editDistance(sb, sc)
			d3 := m11fp_editDistance(sa, sc)
			return d1*10000 + d2*100 + d3
		}
	}
}
