// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ForeignObjectMapFilter1000FFICheatcode

import (
	"strconv"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		obj := make(map[string]int, n)
		for i := 0; i < n; i++ {
			obj["k"+strconv.Itoa(i)] = i + 1
		}
		return func(_ int) int {
			out := make(map[string]int, len(obj)/2)
			for k, v := range obj {
				mv := v*3 + 1
				if mv%2 == 0 {
					out[k] = mv
				}
			}
			total := len(out)
			for _, v := range out {
				total += v
			}
			return total
		}
	}
}
