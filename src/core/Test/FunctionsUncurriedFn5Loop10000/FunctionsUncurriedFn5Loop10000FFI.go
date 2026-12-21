// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FunctionsUncurriedFn5Loop10000FFI

func fu5FFI_calc5(a, b, c, d, e int) int {
	return (a*3 + b*2 + c - d + e) % 1000003
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		f := fu5FFI_calc5
		return func(count int) int {
			acc := 1
			for i := 0; i < count; i++ {
				acc = f(acc, i+1, i%17, i%7, (i%13)+1)
			}
			return acc
		}
	}
}
