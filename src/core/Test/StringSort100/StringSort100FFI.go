// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringSort100FFI

import (
	"sort"
	"strconv"
)

func ss100FFI_sort(xs []string) []string {
	out := make([]string, len(xs))
	copy(out, xs)
	sort.Strings(out)
	return out
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		words := make([]string, n)
		for i := 0; i < n; i++ {
			words[i] = "word_" + strconv.Itoa((i*73+19)%97) + "_" + strconv.Itoa(i)
		}
		return func(count int) int {
			sorted := ss100FFI_sort(words[:count])
			acc := 0
			for idx, s := range sorted {
				acc += (1 + idx%3) * (len(s)*17 + int(s[5]))
			}
			return acc
		}
	}
}
