// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldableTraverseEffect1000FFI

func fteFFI_traverse[A, B any](f func(A) func() B, xs []A) []B {
	out := make([]B, len(xs))
	for i, x := range xs {
		out[i] = f(x)()
	}
	return out
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			ref := new(int)
			prefix := fteFFI_traverse(func(x int) func() int {
				return func() int {
					*ref += x
					return *ref
				}
			}, input[:count])
			total := 0
			for i, v := range prefix {
				total += (1 + i%2) * v
			}
			return total
		}
	}
}
