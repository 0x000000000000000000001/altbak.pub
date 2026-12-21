// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphBfsTopo500FFI

type gbtFFI_item struct{ node, depth int }
type gbtFFI_cons struct {
	h gbtFFI_item
	t *gbtFFI_cons
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		graph := make(map[int][]int, n)
		for u := 0; u < n; u++ {
			graph[u] = []int{(u*3 + 1) % n, (u*7 + 5) % n, (u + 13) % n}
		}
		return func(_ int) int {
			visited := map[int]struct{}{0: {}}
			var front *gbtFFI_cons
			back := &gbtFFI_cons{h: gbtFFI_item{0, 0}}
			acc := 0
			for {
				if front == nil {
					if back == nil {
						break
					}
					for back != nil {
						front = &gbtFFI_cons{h: back.h, t: front}
						back = back.t
					}
				}
				cur := front.h
				front = front.t
				for _, nxt := range graph[cur.node] {
					if _, seen := visited[nxt]; !seen {
						visited[nxt] = struct{}{}
						back = &gbtFFI_cons{h: gbtFFI_item{nxt, cur.depth + 1}, t: back}
					}
				}
				acc = (acc + cur.node*17 + cur.depth*31) % 1000003
			}
			return acc
		}
	}
}
