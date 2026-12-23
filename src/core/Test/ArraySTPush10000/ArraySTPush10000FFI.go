// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArraySTPush10000FFI

func aspFFI_runST(f func() []int) []int { return f() }

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			built := aspFFI_runST(func() []int {
				var arr []int
				push := func(v int) func() {
					return func() { arr = append(arr, v) }
				}
				for i := 1; i <= count; i++ {
					push(i)()
				}
				return arr
			})
			total := 0
			for i, v := range built {
				total += (1 + i%2) * v
			}
			return total
		}
	}
}
