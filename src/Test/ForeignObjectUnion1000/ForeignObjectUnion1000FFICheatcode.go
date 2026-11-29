// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ForeignObjectUnion1000FFICheatcode

import (
	"strconv"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		half := n / 2
		left := make(map[string]int, n)
		right := make(map[string]int, n)
		for i := 0; i < n; i++ {
			left["k"+strconv.Itoa(i)] = i + 1
			right["k"+strconv.Itoa(i+half)] = i + 10001
		}
		return func(_ int) int {
			merged := make(map[string]int, len(left)+len(right))
			for k, v := range right {
				merged[k] = v
			}
			for k, v := range left {
				merged[k] = v
			}
			total := len(merged)
			for _, v := range merged {
				total += v
			}
			return total
		}
	}
}
