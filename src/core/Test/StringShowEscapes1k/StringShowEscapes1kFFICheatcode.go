// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringShowEscapes1kFFICheatcode

import (
	"strings"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := strings.Repeat("line\"a\\b\tc\n123456789", n)
		return func(_ int) int {
			var b strings.Builder
			b.Grow(len(input) + len(input)/4 + 2)
			b.WriteByte('"')
			for i := 0; i < len(input); i++ {
				switch c := input[i]; c {
				case '\\':
					b.WriteString(`\\`)
				case '"':
					b.WriteString(`\"`)
				case '\n':
					b.WriteString(`\n`)
				case '\r':
					b.WriteString(`\r`)
				case '\t':
					b.WriteString(`\t`)
				default:
					b.WriteByte(c)
				}
			}
			b.WriteByte('"')
			out := b.String()
			total := 0
			for i := 0; i < len(out); i++ {
				total += int(out[i])
			}
			return total
		}
	}
}
