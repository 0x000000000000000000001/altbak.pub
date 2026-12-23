// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TailRecMEffect10000FFI

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			ref := 1
			step := func(i int) (int, bool) {
				if i >= count {
					return ref, true
				}
				ref = (ref*3 + i + 7) % 1000003
				return i + 1, false
			}
			cur := 0
			for {
				nxt, done := step(cur)
				if done {
					return nxt
				}
				cur = nxt
			}
		}
	}
}
