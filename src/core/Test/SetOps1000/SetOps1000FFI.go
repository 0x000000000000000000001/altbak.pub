// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_SetOps1000FFI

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
			sa := make(map[int]struct{}, count)
			for i := 0; i < count; i++ {
				sa[as[i]] = struct{}{}
			}
			sb := make(map[int]struct{}, count)
			for i := 0; i < count; i++ {
				sb[bs[i]] = struct{}{}
			}
			su := make(map[int]struct{}, len(sa)+len(sb))
			for x := range sa {
				su[x] = struct{}{}
			}
			for x := range sb {
				su[x] = struct{}{}
			}
			s1, s2 := 0, 0
			for x := range sa {
				if _, ok := sb[x]; ok {
					s1 = (s1 + x) % 1000003
				} else {
					s2 = (s2 + x) % 1000003
				}
			}
			hits := 0
			for i := 0; i < count; i++ {
				if _, ok := su[qs[i]]; ok {
					hits++
				}
			}
			return (hits*13 + s1 + s2 + len(su)) % 1000003
		}
	}
}
