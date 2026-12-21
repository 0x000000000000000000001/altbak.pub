// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringSort100FFICheatcode

import (
	"slices"
	"strconv"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		words := make([]string, n)
		for i := 0; i < n; i++ {
			words[i] = "word_" + strconv.Itoa((i*73+19)%97) + "_" + strconv.Itoa(i)
		}
		return func(count int) int {
			out := make([]string, count)
			copy(out, words[:count])
			slices.Sort(out)
			acc := 0
			for idx, s := range out {
				acc += (1 + idx%3) * (len(s)*17 + int(s[5]))
			}
			return acc
		}
	}
}
