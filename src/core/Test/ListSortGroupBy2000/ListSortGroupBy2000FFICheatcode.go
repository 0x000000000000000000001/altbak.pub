// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ListSortGroupBy2000FFICheatcode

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
			acc := 0
			for i := 0; i < count; {
				v := buf[i]
				j := i + 1
				for j < count && buf[j] == v {
					j++
				}
				acc = (acc*31 + v*(j-i)) % 1000003
				i = j
			}
			return acc
		}
	}
}
