// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringReplaceAll1kFFICheatcode

import (
	"strings"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := strings.Repeat("abc_foo_12", n)
		return func(_ int) int {
			out := strings.ReplaceAll(input, "foo", "barbaz")
			total := 0
			for i := 0; i < len(out); i++ {
				total += int(out[i])
			}
			return total
		}
	}
}
