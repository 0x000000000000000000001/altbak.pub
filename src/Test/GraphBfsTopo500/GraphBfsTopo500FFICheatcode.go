// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GraphBfsTopo500FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		adj := make([][3]int, n)
		for u := 0; u < n; u++ {
			adj[u] = [3]int{(u*3 + 1) % n, (u*7 + 5) % n, (u + 13) % n}
		}
		return func(count int) int {
			vis := make([]uint8, count)
			qNode := make([]int, count)
			qDepth := make([]int, count)
			head, tail, acc := 0, 1, 0
			vis[0] = 1
			for head < tail {
				node, depth := qNode[head], qDepth[head]
				head++
				for _, nxt := range adj[node] {
					if vis[nxt] == 0 {
						vis[nxt] = 1
						qNode[tail] = nxt
						qDepth[tail] = depth + 1
						tail++
					}
				}
				acc = (acc + node*17 + depth*31) % 1000003
			}
			return acc
		}
	}
}
