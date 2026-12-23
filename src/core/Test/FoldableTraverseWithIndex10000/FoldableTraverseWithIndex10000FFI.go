// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldableTraverseWithIndex10000FFI

func ftwiFFI_traverse[A, B any](f func(int, A) (B, bool), xs []A) ([]B, bool) {
	out := make([]B, len(xs))
	for i, x := range xs {
		v, ok := f(i, x)
		if !ok {
			return nil, false
		}
		out[i] = v
	}
	return out, true
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			res, ok := ftwiFFI_traverse(func(i, x int) (int, bool) {
				if x > 0 {
					return x + (i % 7), true
				}
				return 0, false
			}, input[:count])
			if !ok {
				return -1
			}
			total := 0
			for i, v := range res {
				total += (1 + i%2) * v
			}
			return total
		}
	}
}
