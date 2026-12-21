// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringReplaceAll1kFFI

import (
	"strings"
)

func sraFFI_checksum(s string) int {
	total := 0
	for _, r := range s {
		total += int(r)
	}
	return total
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := strings.Repeat("abc_foo_12", n)
		return func(_ int) int {
			return sraFFI_checksum(strings.ReplaceAll(input, "foo", "barbaz"))
		}
	}
}
