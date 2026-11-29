// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringUnconsCountPrefix1kFFICheatcode

import (
	"strings"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := strings.Repeat("alpha123 + beta_45 = gamma9; ", n)
		return func(_ int) int {
			pos := 0
			idx := 0
			acc := 0
			l := len(input)
			for pos < l {
				c := input[pos]
				pos++
				if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
					start := pos
					for pos < l {
						b := input[pos]
						if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' {
							pos++
						} else {
							break
						}
					}
					acc += (1+(pos-start))*(1+idx%3) + int(c)
				} else {
					acc += int(c)
				}
				idx++
			}
			return acc
		}
	}
}
