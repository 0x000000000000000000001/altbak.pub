// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringUnconsCountPrefix1kFFI

import (
	"strings"
)

func sucpFFI_isIdent(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

func sucpFFI_countPrefix(p func(byte) bool, s string) int {
	i := 0
	for i < len(s) && p(s[i]) {
		i++
	}
	return i
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := strings.Repeat("alpha123 + beta_45 = gamma9; ", n)
		return func(_ int) int {
			rem := input
			idx := 0
			acc := 0
			for len(rem) > 0 {
				head := rem[0]
				tail := rem[1:]
				if sucpFFI_isIdent(head) {
					restLen := sucpFFI_countPrefix(sucpFFI_isIdent, tail)
					acc += (1+restLen)*(1+idx%3) + int(head)
					rem = tail[restLen:]
				} else {
					acc += int(head)
					rem = tail
				}
				idx++
			}
			return acc
		}
	}
}
