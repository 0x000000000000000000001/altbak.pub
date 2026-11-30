// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldableFoldMEffect5000FFICheatcode

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := range xs {
			xs[i] = (i*23 + 7) % 997
		}
		return func(count int) int {
			ref := 0
			for i := 0; i < count; i++ {
				ref = (ref + i*3) % 1000003
			}
			for i := 0; i < count; i++ {
				ref = (ref + xs[i]) % 1000003
			}
			eRes := 0
			for i := 0; i < count; i++ {
				if xs[i] < 0 {
					eRes = -1
					break
				}
				eRes = (eRes + xs[i]*5) % 1000003
			}
			effRes := 0
			r17 := ref % 17
			for i := 0; i < count; i++ {
				effRes = (effRes + xs[i] + r17) % 1000003
			}
			return (eRes + effRes + ref) % 1000003
		}
	}
}
