// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DslFreeRun2000FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(n int) int {
			st, em := 17, 0
			for x := 0; x < n; x++ {
				st = (st + x*3 + 7) % 1000003
				if (x & 3) == 0 {
					em = (em*31 + st) % 1000003
				}
			}
			return (st*7 + em) % 1000003
		}
	}
}
