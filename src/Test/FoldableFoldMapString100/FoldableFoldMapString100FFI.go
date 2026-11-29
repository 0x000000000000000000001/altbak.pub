// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldableFoldMapString100FFI

import (
	"strconv"
)

func ffmFFI_foldMap(f func(int) string, xs []int) string {
	acc := ""
	for _, x := range xs {
		acc += f(x)
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			out := ffmFFI_foldMap(func(x int) string { return strconv.Itoa(x) + "," }, input[:count])
			total := 0
			for _, r := range out {
				total += int(r)
			}
			return total
		}
	}
}
