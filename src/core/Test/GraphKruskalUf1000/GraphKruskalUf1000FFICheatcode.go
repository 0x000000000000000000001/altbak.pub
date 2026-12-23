// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphKruskalUf1000FFICheatcode

import (
	"slices"
)

type m17imp_edge struct {
	u, v, w int32
}

func m17imp_ufFind(par []int, x int) int {
	for par[x] != x {
		par[x] = par[par[x]]
		x = par[x]
	}
	return x
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		edges := make([]m17imp_edge, n*3)
		k := 0
		for u := 0; u < n; u++ {
			edges[k] = m17imp_edge{int32(u), int32((u + 1) % n), int32(1 + (u*17+3)%997)}
			k++
			edges[k] = m17imp_edge{int32(u), int32((u*7 + 13) % n), int32(1 + (u*31+11)%997)}
			k++
			edges[k] = m17imp_edge{int32(u), int32((u*13 + 29) % n), int32(1 + (u*47+5)%997)}
			k++
		}
		sorted := make([]m17imp_edge, n*3)
		par := make([]int, n)
		rnk := make([]int, n)
		return func(count int) int {
			m := count * 3
			if m > len(edges) {
				m = len(edges)
			}
			if len(sorted) < m {
				sorted = make([]m17imp_edge, m)
			}
			if len(par) < count {
				par = make([]int, count)
				rnk = make([]int, count)
			}
			work := sorted[:m]
			copy(work, edges[:m])
			slices.SortFunc(work, func(a, b m17imp_edge) int {
				return int(a.w - b.w)
			})
			for i := 0; i < count; i++ {
				par[i] = i
				rnk[i] = 0
			}
			total := 0
			taken := 0
			limit := count - 1
			for i := 0; i < m && taken < limit; i++ {
				e := work[i]
				ru := m17imp_ufFind(par, int(e.u))
				rv := m17imp_ufFind(par, int(e.v))
				if ru != rv {
					if rnk[ru] < rnk[rv] {
						par[ru] = rv
					} else if rnk[ru] > rnk[rv] {
						par[rv] = ru
					} else {
						par[rv] = ru
						rnk[ru]++
					}
					total = (total + int(e.w)) % 1000003
					taken++
				}
			}
			return (total*13 + taken) % 1000003
		}
	}
}
