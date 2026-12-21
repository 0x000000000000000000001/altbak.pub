// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TriePrefixScores1000FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		words := make([][8]uint8, n)
		lens := make([]uint8, n)
		for i := 0; i < n; i++ {
			wlen := 4 + (i % 5)
			lens[i] = uint8(wlen)
			for j := 0; j < wlen; j++ {
				words[i][j] = uint8((i*(j+3) + j*5 + 1) % 8)
			}
		}
		const maxNodes = 6000
		initChildren := make([]int32, maxNodes*8)
		for i := range initChildren {
			initChildren[i] = -1
		}
		children := make([]int32, maxNodes*8)
		counts := make([]int32, maxNodes)
		return func(count int) int {
			copy(children, initChildren)
			clear(counts)
			nextNode := int32(1)
			for i := 0; i < count; i++ {
				node := int32(0)
				wlen := int(lens[i])
				w := &words[i]
				for j := 0; j < wlen; j++ {
					slot := int(node)*8 + int(w[j])
					nxt := children[slot]
					if nxt == -1 {
						nxt = nextNode
						nextNode++
						children[slot] = nxt
						counts[nxt] = 1
					} else {
						counts[nxt]++
					}
					node = nxt
				}
			}
			acc := int64(0)
			for i := 0; i < count; i++ {
				node := int32(0)
				s := int64(0)
				wlen := int(lens[i])
				w := &words[i]
				for j := 0; j < wlen; j++ {
					nxt := children[int(node)*8+int(w[j])]
					if nxt == -1 {
						break
					}
					s += int64(counts[nxt])
					node = nxt
				}
				acc = (acc*7 + s) % 1000003
			}
			return int(acc)
		}
	}
}
