// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphGridDijkstra24FFI

func m16fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m16fp_peekOr(idx int, arr []int) int {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return arr[idx]
}

func m16fp_weightAt(weights []int, idx int) int {
	if idx < 0 || idx >= len(weights) {
		return 1
	}
	return weights[idx]
}

func m16fp_siftUp(idx int, hDist, hNode []int) {
	if idx <= 0 {
		return
	}
	parent := (idx - 1) / 2
	dc := m16fp_peekOr(idx, hDist)
	dp := m16fp_peekOr(parent, hDist)
	if dc < dp {
		nc := m16fp_peekOr(idx, hNode)
		np := m16fp_peekOr(parent, hNode)
		hDist[idx] = dp
		hNode[idx] = np
		hDist[parent] = dc
		hNode[parent] = nc
		m16fp_siftUp(parent, hDist, hNode)
	}
}

func m16fp_siftDown(idx, sz int, hDist, hNode []int) {
	left := idx*2 + 1
	if left >= sz {
		return
	}
	right := left + 1
	dl := m16fp_peekOr(left, hDist)
	smallest := left
	if right < sz {
		dr := m16fp_peekOr(right, hDist)
		if dr < dl {
			smallest = right
		}
	}
	ds := m16fp_peekOr(smallest, hDist)
	dc := m16fp_peekOr(idx, hDist)
	if ds < dc {
		ns := m16fp_peekOr(smallest, hNode)
		nc := m16fp_peekOr(idx, hNode)
		hDist[idx] = ds
		hNode[idx] = ns
		hDist[smallest] = dc
		hNode[smallest] = nc
		m16fp_siftDown(smallest, sz, hDist, hNode)
	}
}

func m16fp_pushHeap(sz, d, u int, hDist, hNode []int) int {
	hDist[sz] = d
	hNode[sz] = u
	m16fp_siftUp(sz, hDist, hNode)
	return sz + 1
}

func m16fp_relax(sz, d, v int, weights, dist, hDist, hNode []int) int {
	nd := d + m16fp_weightAt(weights, v)
	cur := m16fp_peekOr(v, dist)
	if nd < cur {
		dist[v] = nd
		return m16fp_pushHeap(sz, nd, v, hDist, hNode)
	}
	return sz
}

func m16fp_step(size, sz int, weights, dist, hDist, hNode []int) (int, bool) {
	if sz <= 0 {
		return 0, true
	}
	d := m16fp_peekOr(0, hDist)
	u := m16fp_peekOr(0, hNode)
	sz1 := sz - 1
	if sz1 > 0 {
		hDist[0] = m16fp_peekOr(sz1, hDist)
		hNode[0] = m16fp_peekOr(sz1, hNode)
		m16fp_siftDown(0, sz1, hDist, hNode)
	}
	best := m16fp_peekOr(u, dist)
	if d > best {
		return sz1, false
	}
	r := u / size
	c := m16fp_mod(u, size)
	sz2 := sz1
	if r > 0 {
		sz2 = m16fp_relax(sz2, d, u-size, weights, dist, hDist, hNode)
	}
	sz3 := sz2
	if r+1 < size {
		sz3 = m16fp_relax(sz3, d, u+size, weights, dist, hDist, hNode)
	}
	sz4 := sz3
	if c > 0 {
		sz4 = m16fp_relax(sz4, d, u-1, weights, dist, hDist, hNode)
	}
	sz5 := sz4
	if c+1 < size {
		sz5 = m16fp_relax(sz5, d, u+1, weights, dist, hDist, hNode)
	}
	return sz5, false
}

func m16fp_sumDist(i, n, acc int, dist []int) int {
	if i >= n {
		return acc
	}
	return m16fp_sumDist(i+1, n, m16fp_mod(acc*7+m16fp_peekOr(i, dist), 1000003), dist)
}

func m16fp_dijkstraGrid(size int, weights []int) int {
	total := size * size
	const inf = 1000000000
	dist := make([]int, total)
	for i := 0; i < total; i++ {
		dist[i] = inf
	}
	hDist := make([]int, total*8)
	hNode := make([]int, total*8)
	w0 := m16fp_weightAt(weights, 0)
	dist[0] = w0
	hDist[0] = w0
	hNode[0] = 0
	sz := 1
	for {
		var done bool
		sz, done = m16fp_step(size, sz, weights, dist, hDist, hNode)
		if done {
			break
		}
	}
	return m16fp_sumDist(0, total, 0, dist)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		total := n * n
		weights := make([]int, total)
		for i := 0; i < total; i++ {
			weights[i] = 1 + m16fp_mod(i*29+13, 19)
		}
		return func(size int) int {
			return m16fp_dijkstraGrid(size, weights[:size*size])
		}
	}
}
