// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphHuffmanTree1000FFICheatcode

type m18imp_node struct {
	w, sym, l, r int
}

func m18imp_wsum(pool *[512]m18imp_node, idx, depth int) int {
	n := &pool[idx]
	if n.l < 0 {
		return (n.w*depth + n.sym) % 1000003
	}
	return (m18imp_wsum(pool, n.l, depth+1) + m18imp_wsum(pool, n.r, depth+1)) % 1000003
}

func m18imp_up(heap *[256]int, pool *[512]m18imp_node, idx int) {
	for idx > 0 {
		p := (idx - 1) >> 1
		if pool[heap[idx]].w < pool[heap[p]].w {
			heap[idx], heap[p] = heap[p], heap[idx]
			idx = p
		} else {
			break
		}
	}
}

func m18imp_down(heap *[256]int, pool *[512]m18imp_node, sz, idx int) {
	for {
		l := idx*2 + 1
		if l >= sz {
			break
		}
		s := l
		if l+1 < sz && pool[heap[l+1]].w < pool[heap[l]].w {
			s = l + 1
		}
		if pool[heap[s]].w < pool[heap[idx]].w {
			heap[idx], heap[s] = heap[s], heap[idx]
			idx = s
		} else {
			break
		}
	}
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		syms := make([]int, n)
		for i := 0; i < n; i++ {
			syms[i] = (i*37 + 11) % 256
		}
		return func(count int) int {
			var freqs [256]int
			for i := 0; i < count; i++ {
				freqs[syms[i]]++
			}
			var pool [512]m18imp_node
			var heap [256]int
			np := 0
			hsz := 0
			for i := 0; i < 256; i++ {
				if freqs[i] > 0 {
					pool[np] = m18imp_node{w: freqs[i], sym: i, l: -1, r: -1}
					heap[hsz] = np
					np++
					m18imp_up(&heap, &pool, hsz)
					hsz++
				}
			}
			for hsz > 1 {
				a := heap[0]
				hsz--
				heap[0] = heap[hsz]
				if hsz > 0 {
					m18imp_down(&heap, &pool, hsz, 0)
				}
				b := heap[0]
				hsz--
				heap[0] = heap[hsz]
				if hsz > 0 {
					m18imp_down(&heap, &pool, hsz, 0)
				}
				pool[np] = m18imp_node{w: pool[a].w + pool[b].w, sym: -1, l: a, r: b}
				heap[hsz] = np
				np++
				m18imp_up(&heap, &pool, hsz)
				hsz++
			}
			bits := m18imp_wsum(&pool, heap[0], 0)
			for i := 0; i < 256; i++ {
				bits = (bits*3 + freqs[i]) % 1000003
			}
			return bits
		}
	}
}
