// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_SetOps1000FFICheatcode

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		as := make([]int, size)
		bs := make([]int, size)
		qs := make([]int, size)
		for i := 0; i < size; i++ {
			as[i] = (i*37 + 11) % 1500
			bs[i] = 500 + (i*43+7)%1500
			qs[i] = (i * 29) % 2200
		}
		return func(count int) int {
			var sa, sb [2200]uint8
			for i := 0; i < count; i++ {
				sa[as[i]] = 1
				sb[bs[i]] = 1
			}
			suSize, s1, s2 := 0, 0, 0
			for x := 0; x < 2200; x++ {
				if sa[x]|sb[x] != 0 {
					suSize++
				}
				if sa[x] != 0 {
					if sb[x] != 0 {
						s1 = (s1 + x) % 1000003
					} else {
						s2 = (s2 + x) % 1000003
					}
				}
			}
			hits := 0
			for i := 0; i < count; i++ {
				x := qs[i]
				if sa[x]|sb[x] != 0 {
					hits++
				}
			}
			return (hits*13 + s1 + s2 + suSize) % 1000003
		}
	}
}
