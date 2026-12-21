// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_UnfoldableUnfoldrRange10000FFI

func uurFFI_unfoldr[A, B any](f func(B) (A, B, bool), seed B) []A {
	var out []A
	s := seed
	for {
		v, next, ok := f(s)
		if !ok {
			return out
		}
		out = append(out, v)
		s = next
	}
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			arr := uurFFI_unfoldr(func(i int) (int, int, bool) {
				if i > count {
					return 0, 0, false
				}
				return i, i + 1, true
			}, 1)
			total := 0
			for i, v := range arr {
				total += (1 + i%2) * v
			}
			return total
		}
	}
}
