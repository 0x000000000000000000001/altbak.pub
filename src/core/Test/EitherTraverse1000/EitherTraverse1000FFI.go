// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_EitherTraverse1000FFI

func etFFI_traverse(xs []int, limit int) ([]int, bool) {
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		if x > limit {
			return nil, false
		}
		out = append(out, x*3+1)
	}
	return out, true
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := range xs {
			xs[i] = i + 1
		}
		return func(count int) int {
			ys1, ok1 := etFFI_traverse(xs[:count], 2000)
			r1 := -1
			if ok1 {
				r1 = 0
				for _, v := range ys1 {
					r1 = (r1 + v) % 1000003
				}
			}
			ys2, ok2 := etFFI_traverse(xs[:count], 950)
			r2 := 77
			if ok2 {
				r2 = len(ys2)
			}
			return r1 + r2
		}
	}
}
