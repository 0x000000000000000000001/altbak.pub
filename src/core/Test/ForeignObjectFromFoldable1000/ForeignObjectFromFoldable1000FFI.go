// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ForeignObjectFromFoldable1000FFI

import (
	"strconv"
)

type foffFFI_Pair struct{ k string; v int }

func foffFFI_fold(f func(int) func(string) func(int) int, init int, m map[string]int) int {
	acc := init
	for k, v := range m {
		acc = f(acc)(k)(v)
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		pairs := make([]foffFFI_Pair, n)
		for i := 0; i < n; i++ {
			pairs[i] = foffFFI_Pair{"k" + strconv.Itoa(i), i + 1}
		}
		return func(count int) int {
			m := make(map[string]int)
			for _, p := range pairs[:count] {
				m[p.k] = p.v
			}
			return foffFFI_fold(func(acc int) func(string) func(int) int {
				return func(_ string) func(int) int {
					return func(v int) int { return acc + v }
				}
			}, len(m), m)
		}
	}
}
