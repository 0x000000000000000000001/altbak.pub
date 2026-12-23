// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayPartitionSpan5000FFICheatcode

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := range xs {
			xs[i] = (i*41 + 7) % 5000
		}
		return func(count int) int {
			s1, yesIdx, s2, restLen := 0, 0, 0, 0
			spanOpen := true
			for i := 0; i < count; i++ {
				x := xs[i]
				if x%3 == 0 {
					s1 = (s1 + (x+yesIdx*2)%1000003) % 1000003
					yesIdx++
				} else if spanOpen && x < 4500 {
					s2 = (s2 + x) % 1000003
				} else {
					spanOpen = false
					restLen++
				}
			}
			return (s1 + s2 + restLen) % 1000003
		}
	}
}
