// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringRegexTokenize1kFFICheatcode

import (
	"regexp"
	"strings"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := strings.Repeat("let value42 = (alpha + beta9) * 123 - gamma\n", n)
		re := regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*|[0-9]+|[+*/=()-]+|[ \t\n]+)`)
		return func(_ int) int {
			rem := input
			idx := 0
			acc := 0
			for len(rem) > 0 {
				loc := re.FindStringIndex(rem)
				if loc == nil || loc[1] == 0 {
					break
				}
				acc += loc[1] * (1 + idx%3)
				rem = rem[loc[1]:]
				idx++
			}
			return acc
		}
	}
}
