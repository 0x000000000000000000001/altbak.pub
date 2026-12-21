// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ExceptionsTryLoop100FFI

func etlFFI_try(fn func() int) (res int, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	return fn(), true
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			acc := 0
			for i := 1; i <= count; i++ {
				if next, ok := etlFFI_try(func() int { return acc + i }); ok {
					acc = next
				}
			}
			return acc
		}
	}
}
