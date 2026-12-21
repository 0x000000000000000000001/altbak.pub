// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldableFindLast10000FFI

func fflFFI_find[A any](p func(A) bool, xs []A) (A, bool) {
	for _, x := range xs {
		if p(x) {
			return x, true
		}
	}
	var zero A
	return zero, false
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			a, okA := fflFFI_find(func(x int) bool { return x == 9999 }, input[:count])
			if !okA {
				a = 0
			}
			b, okB := fflFFI_find(func(x int) bool { return x == -1 }, input[:count])
			if !okB {
				b = -1
			}
			return a + b
		}
	}
}
