// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldableFoldMapString100FFICheatcode

import (
	"strconv"
	"strings"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := range input {
			input[i] = i + 1
		}
		return func(count int) int {
			var b strings.Builder
			b.Grow(count * 4)
			for i := 0; i < count; i++ {
				b.WriteString(strconv.Itoa(input[i]))
				b.WriteByte(',')
			}
			out := b.String()
			total := 0
			for i := 0; i < len(out); i++ {
				total += int(out[i])
			}
			return total
		}
	}
}
