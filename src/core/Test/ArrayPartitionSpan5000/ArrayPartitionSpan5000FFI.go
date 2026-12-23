// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayPartitionSpan5000FFI

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := range xs {
			xs[i] = (i*41 + 7) % 5000
		}
		return func(count int) int {
			yes := make([]int, 0, count/2)
			no := make([]int, 0, count)
			for i := 0; i < count; i++ {
				if xs[i]%3 == 0 {
					yes = append(yes, xs[i])
				} else {
					no = append(no, xs[i])
				}
			}
			indexed := make([]int, len(yes))
			for i, x := range yes {
				indexed[i] = (x + i*2) % 1000003
			}
			split := 0
			for split < len(no) && no[split] < 4500 {
				split++
			}
			rev := make([]int, split)
			for i := 0; i < split; i++ {
				rev[i] = no[split-1-i]
			}
			s1, s2 := 0, 0
			for _, x := range indexed {
				s1 = (s1 + x) % 1000003
			}
			for _, x := range rev {
				s2 = (s2 + x) % 1000003
			}
			return (s1 + s2 + (len(no) - split)) % 1000003
		}
	}
}
