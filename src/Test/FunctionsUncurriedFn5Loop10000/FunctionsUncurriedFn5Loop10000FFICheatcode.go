// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FunctionsUncurriedFn5Loop10000FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			acc := 1
			for i := 0; i < count; i++ {
				acc = (acc*3 + (i+1)*2 + (i % 17) - (i % 7) + (i % 13) + 1) % 1000003
			}
			return acc
		}
	}
}
