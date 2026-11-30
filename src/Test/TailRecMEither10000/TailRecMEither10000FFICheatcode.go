// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TailRecMEither10000FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			a, b := 1, 2
			for i := 0; i < count; i++ {
				if a < 0 {
					return -1
				}
				na := (a + b + i) % 1000003
				nb := (b*3 + a + 1) % 1000003
				a, b = na, nb
			}
			return (a*7 + b*13) % 1000003
		}
	}
}
