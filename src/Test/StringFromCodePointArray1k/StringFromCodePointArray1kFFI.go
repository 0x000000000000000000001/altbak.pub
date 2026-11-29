// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringFromCodePointArray1kFFI

import (
	"strings"
)

func sfcpaFFI_fromCodePoints(cps []rune) string {
	var b strings.Builder
	b.Grow(len(cps))
	for _, r := range cps {
		b.WriteRune(r)
	}
	return b.String()
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		sample := strings.Repeat("a😀é", n) + "z"
		cps := []rune(sample)
		return func(_ int) int {
			out := sfcpaFFI_fromCodePoints(cps)
			total := 0
			for _, r := range out {
				total += int(r)
			}
			return total
		}
	}
}
