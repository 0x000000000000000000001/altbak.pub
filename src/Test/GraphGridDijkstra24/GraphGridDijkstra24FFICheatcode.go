// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphGridDijkstra24FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		total0 := n * n
		weights := make([]int32, total0)
		for i := 0; i < total0; i++ {
			weights[i] = int32(1 + (i*29+13)%19)
		}
		dist := make([]int32, total0)
		hd := make([]int32, total0*8)
		hn := make([]int32, total0*8)
		return func(sz int) int {
			total := sz * sz
			if len(dist) < total {
				dist = make([]int32, total)
				hd = make([]int32, total*8)
				hn = make([]int32, total*8)
			}
			for i := 0; i < total; i++ {
				dist[i] = 1000000000
			}
			dist[0] = weights[0]
			hd[0] = weights[0]
			hn[0] = 0
			hsz := 1
			var nbs [4]int
			for hsz > 0 {
				d := hd[0]
				u := int(hn[0])
				hsz--
				if hsz > 0 {
					hd[0] = hd[hsz]
					hn[0] = hn[hsz]
					idx := 0
					for {
						l := idx*2 + 1
						if l >= hsz {
							break
						}
						s := l
						if l+1 < hsz && hd[l+1] < hd[l] {
							s = l + 1
						}
						if hd[s] < hd[idx] {
							hd[idx], hd[s] = hd[s], hd[idx]
							hn[idx], hn[s] = hn[s], hn[idx]
							idx = s
						} else {
							break
						}
					}
				}
				if d > dist[u] {
					continue
				}
				r := u / sz
				c := u % sz
				nn := 0
				if r > 0 {
					nbs[nn] = u - sz
					nn++
				}
				if r+1 < sz {
					nbs[nn] = u + sz
					nn++
				}
				if c > 0 {
					nbs[nn] = u - 1
					nn++
				}
				if c+1 < sz {
					nbs[nn] = u + 1
					nn++
				}
				for k := 0; k < nn; k++ {
					v := nbs[k]
					nd := d + weights[v]
					if nd < dist[v] {
						dist[v] = nd
						idx := hsz
						hsz++
						hd[idx] = nd
						hn[idx] = int32(v)
						for idx > 0 {
							p := (idx - 1) >> 1
							if hd[idx] < hd[p] {
								hd[idx], hd[p] = hd[p], hd[idx]
								hn[idx], hn[p] = hn[p], hn[idx]
								idx = p
							} else {
								break
							}
						}
					}
				}
			}
			acc := 0
			for i := 0; i < total; i++ {
				acc = (acc*7 + int(dist[i])) % 1000003
			}
			return acc
		}
	}
}
