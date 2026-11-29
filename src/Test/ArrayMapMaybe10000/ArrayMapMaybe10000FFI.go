// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayMapMaybe10000FFI

func ammFFI_mapMaybe[A, B any](f func(A) (B, bool), xs []A) []B {
	out := make([]B, 0)
	for _, x := range xs {
		if v, ok := f(x); ok {
			out = append(out, v)
		}
	}
	return out
}

func ammFFI_foldl[A, B any](f func(B) func(A) B, init B, xs []A) B {
	acc := init
	for _, x := range xs {
		acc = f(acc)(x)
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			mapped := ammFFI_mapMaybe(func(x int) (int, bool) {
				if x%3 == 0 {
					return 0, false
				}
				return x*2 + 1, true
			}, input[:count])
			type accT struct{ idx, total int }
			res := ammFFI_foldl(func(a accT) func(int) accT {
				return func(v int) accT { return accT{a.idx + 1, a.total + (1+a.idx%2)*v} }
			}, accT{}, mapped)
			return res.total
		}
	}
}
