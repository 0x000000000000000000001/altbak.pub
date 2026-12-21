// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_STArrayPeekPoke10000FFI

func sappFFI_runST(f func() []int) []int { return f() }

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			updated := sappFFI_runST(func() []int {
				arr := make([]int, count)
				copy(arr, input[:count])
				peek := func(i int) func() (int, bool) {
					return func() (int, bool) {
						if i >= 0 && i < len(arr) {
							return arr[i], true
						}
						return 0, false
					}
				}
				poke := func(i, v int) func() bool {
					return func() bool {
						if i >= 0 && i < len(arr) {
							arr[i] = v
							return true
						}
						return false
					}
				}
				for i := 0; i < count; i++ {
					if v, ok := peek(i)(); ok {
						poke(i, v+1)()
					}
				}
				return arr
			})
			total := 0
			for i, v := range updated {
				total += (1 + i%2) * v
			}
			return total
		}
	}
}
