// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayConcat100x100FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		chunks := make([][]int, n)
		for i := 0; i < n; i++ {
			ch := make([]int, 100)
			for j := 0; j < 100; j++ {
				ch[j] = i*100 + j + 1
			}
			chunks[i] = ch
		}
		return func(count int) int {
			totalLen := 0
			for i := 0; i < count; i++ {
				totalLen += len(chunks[i])
			}
			flat := make([]int, totalLen)
			pos := 0
			for i := 0; i < count; i++ {
				pos += copy(flat[pos:], chunks[i])
			}
			total := 0
			for i, v := range flat {
				total += (1 + (i & 1)) * v
			}
			return total
		}
	}
}
