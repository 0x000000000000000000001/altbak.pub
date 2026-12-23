// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DpEditDistance80FFICheatcode

func m11imp_editDist(a, b, buf0, buf1 []int) int {
	m := len(a)
	n := len(b)
	prev, curr := buf0, buf1
	for j := 0; j <= n; j++ {
		prev[j] = j
	}
	for i := 1; i <= m; i++ {
		curr[0] = i
		ca := a[i-1]
		for j := 1; j <= n; j++ {
			diag := prev[j-1]
			if ca == b[j-1] {
				curr[j] = diag
			} else {
				mn := diag
				if prev[j] < mn {
					mn = prev[j]
				}
				if curr[j-1] < mn {
					mn = curr[j-1]
				}
				curr[j] = 1 + mn
			}
		}
		prev, curr = curr, prev
	}
	return prev[n]
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		a := make([]int, n)
		b := make([]int, n)
		c := make([]int, n)
		for i := 0; i < n; i++ {
			a[i] = 97 + (i*5+7)%13
			b[i] = 97 + (i*9+7)%13
			c[i] = 97 + (i*11+7)%13
		}
		buf0 := make([]int, n+1)
		buf1 := make([]int, n+1)
		return func(count int) int {
			if len(buf0) < count+1 {
				buf0 = make([]int, count+1)
				buf1 = make([]int, count+1)
			}
			sa := a[:count]
			sb := b[:count]
			sc := c[:count]
			d1 := m11imp_editDist(sa, sb, buf0, buf1)
			d2 := m11imp_editDist(sb, sc, buf0, buf1)
			d3 := m11imp_editDist(sa, sc, buf0, buf1)
			return d1*10000 + d2*100 + d3
		}
	}
}
