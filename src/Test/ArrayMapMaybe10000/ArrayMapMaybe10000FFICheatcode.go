// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayMapMaybe10000FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			out := make([]int, 0, count)
			for _, x := range input[:count] {
				if x%3 != 0 {
					out = append(out, x*2+1)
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
