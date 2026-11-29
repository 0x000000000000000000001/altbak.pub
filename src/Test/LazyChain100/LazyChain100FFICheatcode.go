// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_LazyChain100FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			total := 0
			for r := 10; r > 0; r-- {
				x := r
				for k := count; k > 0; k-- {
					x = (x + k) % 1000003
					x = (x*2 + 1) % 1000003
					x = (x + k) % 1000003
				}
				total += x
			}
			return total
		}
	}
}
