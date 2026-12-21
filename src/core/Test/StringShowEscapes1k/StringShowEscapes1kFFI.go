// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_StringShowEscapes1kFFI

import (
	"strings"
)

func sseFFI_show(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for _, r := range s {
		switch r {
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
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := strings.Repeat("line\"a\\b\tc\n123456789", n)
		return func(_ int) int {
			out := sseFFI_show(input)
			total := 0
			for _, r := range out {
				total += int(r)
			}
			return total
		}
	}
}
