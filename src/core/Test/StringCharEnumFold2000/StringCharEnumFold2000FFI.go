// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringCharEnumFold2000FFI

import (
	"strings"
)

func scefFFI_transform(r rune) rune {
	if r >= 97 && r <= 122 {
		return r - 32
	}
	if r >= 65 && r <= 90 {
		return r + 32
	}
	if r >= 224 && r <= 246 {
		return r - 32
	}
	return r
}

func MakeAction(reps int) func() func(int) int {
	return func() func(int) int {
		big := strings.Repeat("Hello_World_0123_éàü_PureScript_", reps)
		return func(_ int) int {
			runes := []rune(big)
			for i, r := range runes {
				runes[i] = scefFFI_transform(r)
			}
			rebuilt := string(runes)
			hash, cuLen := 0, 0
			for _, r := range rebuilt {
				hash = (hash*31 + int(r)) % 1000003
				cuLen++
			}
			return (hash + cuLen) % 1000003
		}
	}
}
