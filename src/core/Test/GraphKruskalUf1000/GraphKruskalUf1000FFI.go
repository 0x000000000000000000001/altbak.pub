// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphKruskalUf1000FFI

import (
	"slices"
)

type m17fp_edge struct {
	u, v, w int
}

type m17fp_state struct {
	i, taken, total int
}

func m17fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m17fp_peekOr(idx int, arr []int) int {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return arr[idx]
}

func m17fp_findRoot(x int, parent []int) int {
	p := m17fp_peekOr(x, parent)
	if p == x {
		return x
	}
	root := m17fp_findRoot(p, parent)
	parent[x] = root
	return root
}

func m17fp_step(n, m int, sorted []m17fp_edge, parent, rank []int, st m17fp_state) (m17fp_state, int, bool) {
	if st.i >= m || st.taken >= n-1 {
		return st, m17fp_mod(st.total*13+st.taken, 1000003), true
	}
	e := sorted[st.i]
	ru := m17fp_findRoot(e.u, parent)
	rv := m17fp_findRoot(e.v, parent)
	if ru == rv {
		return m17fp_state{i: st.i + 1, taken: st.taken, total: st.total}, 0, false
	}
	rku := m17fp_peekOr(ru, rank)
	rkv := m17fp_peekOr(rv, rank)
	if rku < rkv {
		parent[ru] = rv
	} else if rku > rkv {
		parent[rv] = ru
	} else {
		parent[rv] = ru
		rank[ru] = rku + 1
	}
	return m17fp_state{
		i:     st.i + 1,
		taken: st.taken + 1,
		total: m17fp_mod(st.total+e.w, 1000003),
	}, 0, false
}

func m17fp_kruskal(n int, edges []m17fp_edge) int {
	sorted := make([]m17fp_edge, len(edges))
	copy(sorted, edges)
	slices.SortStableFunc(sorted, func(a, b m17fp_edge) int {
		if a.w < b.w {
			return -1
		}
		if a.w > b.w {
			return 1
		}
		return 0
	})
	parent := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
	}
	rank := make([]int, n)
	st := m17fp_state{i: 0, taken: 0, total: 0}
	m := len(sorted)
	for {
		var res int
		var done bool
		st, res, done = m17fp_step(n, m, sorted, parent, rank, st)
		if done {
			return res
		}
	}
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		edges := make([]m17fp_edge, 0, n*3)
		for u := 0; u < n; u++ {
			edges = append(edges,
				m17fp_edge{u: u, v: m17fp_mod(u+1, n), w: 1 + m17fp_mod(u*17+3, 997)},
				m17fp_edge{u: u, v: m17fp_mod(u*7+13, n), w: 1 + m17fp_mod(u*31+11, 997)},
				m17fp_edge{u: u, v: m17fp_mod(u*13+29, n), w: 1 + m17fp_mod(u*47+5, 997)},
			)
		}
		return func(count int) int {
			m := count * 3
			if m > len(edges) {
				m = len(edges)
			}
			return m17fp_kruskal(count, edges[:m])
		}
	}
}
