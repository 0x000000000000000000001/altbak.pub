// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_EitherTraverse1000FFICheatcode

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := range xs {
			xs[i] = i + 1
		}
		return func(count int) int {
			out1 := make([]int, count)
			ok1 := true
			for i := 0; i < count; i++ {
				if xs[i] > 2000 {
					ok1 = false
					break
				}
				out1[i] = xs[i]*3 + 1
			}
			r1 := -1
			if ok1 {
				r1 = 0
				for _, v := range out1 {
					r1 = (r1 + v) % 1000003
				}
			}
			ok2 := true
			for i := 0; i < count; i++ {
				if xs[i] > 950 {
					ok2 = false
					break
				}
			}
			r2 := 77
			if ok2 {
				r2 = count
			}
			return r1 + r2
		}
	}
}
