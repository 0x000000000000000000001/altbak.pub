// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphHuffmanTree1000FFI

type m18fp_hTree interface {
	m18fp_isHTree()
}

type m18fp_hLeaf struct {
	w, sym int
}

type m18fp_hNode struct {
	w    int
	l, r m18fp_hTree
}

func (*m18fp_hLeaf) m18fp_isHTree() {}
func (*m18fp_hNode) m18fp_isHTree() {}

func m18fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m18fp_treeWeight(t m18fp_hTree) int {
	switch v := t.(type) {
	case *m18fp_hLeaf:
		return v.w
	case *m18fp_hNode:
		return v.w
	default:
		return 0
	}
}

func m18fp_siftUp(idx int, heap []m18fp_hTree) {
	if idx <= 0 {
		return
	}
	p := (idx - 1) / 2
	c := heap[idx]
	pv := heap[p]
	if m18fp_treeWeight(c) < m18fp_treeWeight(pv) {
		heap[idx] = pv
		heap[p] = c
		m18fp_siftUp(p, heap)
	}
}

func m18fp_siftDown(idx, sz int, heap []m18fp_hTree) {
	l := idx*2 + 1
	if l >= sz {
		return
	}
	r := l + 1
	smallest := l
	if r < sz && m18fp_treeWeight(heap[r]) < m18fp_treeWeight(heap[l]) {
		smallest = r
	}
	if m18fp_treeWeight(heap[smallest]) < m18fp_treeWeight(heap[idx]) {
		heap[idx], heap[smallest] = heap[smallest], heap[idx]
		m18fp_siftDown(smallest, sz, heap)
	}
}

func m18fp_fill(i, n int, freqs []int, heap []m18fp_hTree) []m18fp_hTree {
	if i >= n {
		return heap
	}
	w := freqs[i]
	if w > 0 {
		pos := len(heap)
		heap = append(heap, &m18fp_hLeaf{w: w, sym: i})
		m18fp_siftUp(pos, heap)
	}
	return m18fp_fill(i+1, n, freqs, heap)
}

func m18fp_popMin(sz int, heap []m18fp_hTree) m18fp_hTree {
	top := heap[0]
	lastIdx := sz - 1
	if lastIdx > 0 {
		heap[0] = heap[lastIdx]
		m18fp_siftDown(0, lastIdx, heap)
	}
	return top
}

func m18fp_merge(sz int, heap []m18fp_hTree) {
	if sz <= 1 {
		return
	}
	a := m18fp_popMin(sz, heap)
	b := m18fp_popMin(sz-1, heap)
	combined := &m18fp_hNode{w: m18fp_treeWeight(a) + m18fp_treeWeight(b), l: a, r: b}
	insPos := sz - 2
	heap[insPos] = combined
	m18fp_siftUp(insPos, heap)
	m18fp_merge(sz-1, heap)
}

func m18fp_buildHuffman(freqs []int) m18fp_hTree {
	heap := m18fp_fill(0, len(freqs), freqs, nil)
	if len(heap) == 0 {
		return &m18fp_hLeaf{w: 0, sym: 0}
	}
	m18fp_merge(len(heap), heap)
	return heap[0]
}

func m18fp_weightedDepthSum(depth int, t m18fp_hTree) int {
	switch v := t.(type) {
	case *m18fp_hLeaf:
		return m18fp_mod(v.w*depth+v.sym, 1000003)
	case *m18fp_hNode:
		return m18fp_mod(
			m18fp_weightedDepthSum(depth+1, v.l)+m18fp_weightedDepthSum(depth+1, v.r),
			1000003,
		)
	default:
		return 0
	}
}

func m18fp_countLoop(i, n int, xs, freqs []int) {
	if i >= n {
		return
	}
	s := xs[i]
	freqs[s] = freqs[s] + 1
	m18fp_countLoop(i+1, n, xs, freqs)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		syms := make([]int, n)
		for i := 0; i < n; i++ {
			syms[i] = m18fp_mod(i*37+11, 256)
		}
		return func(count int) int {
			freqs := make([]int, 256)
			m18fp_countLoop(0, count, syms, freqs)
			tree := m18fp_buildHuffman(freqs)
			bits := m18fp_weightedDepthSum(0, tree)
			check := bits
			for _, f := range freqs {
				check = m18fp_mod(check*3+f, 1000003)
			}
			return check
		}
	}
}
