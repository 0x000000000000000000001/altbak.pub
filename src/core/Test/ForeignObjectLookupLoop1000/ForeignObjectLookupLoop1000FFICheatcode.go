// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ForeignObjectLookupLoop1000FFICheatcode

import (
	"strconv"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		obj := make(map[string]int, n)
		queries := make([]string, n)
		for i := 0; i < n; i++ {
			obj["k"+strconv.Itoa(i)] = i + 1
			if i%2 == 0 {
				queries[i] = "k" + strconv.Itoa(i)
			} else {
				queries[i] = "m" + strconv.Itoa(i)
			}
		}
		return func(count int) int {
			acc := 0
			for i := 0; i < count; i++ {
				acc += obj[queries[i]]
			}
			return acc
		}
	}
}
