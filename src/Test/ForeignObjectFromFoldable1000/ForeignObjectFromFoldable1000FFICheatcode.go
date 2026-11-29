// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ForeignObjectFromFoldable1000FFICheatcode

import (
	"strconv"
)

type foffCC_Pair struct{ k string; v int }

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		pairs := make([]foffCC_Pair, n)
		for i := 0; i < n; i++ {
			pairs[i] = foffCC_Pair{"k" + strconv.Itoa(i), i + 1}
		}
		return func(count int) int {
			m := make(map[string]int, count)
			for _, p := range pairs[:count] {
				m[p.k] = p.v
			}
			total := len(m)
			for _, v := range m {
				total += v
			}
			return total
		}
	}
}
