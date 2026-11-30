// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ListSortGroupBy2000FFI

import (
	"slices"
)

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := 0; i < size; i++ {
			xs[i] = ((i+1)*73 + 19) % 199
		}
		return func(count int) int {
			buf := make([]int, count)
			copy(buf, xs[:count])
			slices.Sort(buf)
			var groups [][]int
			for _, v := range buf {
				if n := len(groups); n > 0 && groups[n-1][0] == v {
					groups[n-1] = append(groups[n-1], v)
				} else {
					groups = append(groups, []int{v})
				}
			}
			acc := 0
			for _, g := range groups {
				acc = (acc*31 + g[0]*len(g)) % 1000003
			}
			return acc
		}
	}
}
