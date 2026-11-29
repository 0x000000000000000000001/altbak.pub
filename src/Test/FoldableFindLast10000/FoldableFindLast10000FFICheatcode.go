// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldableFindLast10000FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			a := 0
			for i := 0; i < count; i++ {
				if input[i] == 9999 {
					a = input[i]
					break
				}
			}
			b := -1
			for i := 0; i < count; i++ {
				if input[i] == -1 {
					b = input[i]
					break
				}
			}
			return a + b
		}
	}
}
