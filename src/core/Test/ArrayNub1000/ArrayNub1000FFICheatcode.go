// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayNub1000FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := 0; i < n; i++ {
			input[i] = (i*37 + 13) % 251
		}
		return func(count int) int {
			seen := make(map[int]struct{}, count)
			out := make([]int, 0, count)
			for i := 0; i < count; i++ {
				v := input[i]
				if _, ok := seen[v]; !ok {
					seen[v] = struct{}{}
					out = append(out, v)
				}
			}
			total := 0
			for i, v := range out {
				total += (1 + (i & 1)) * v
			}
			return total
		}
	}
}
