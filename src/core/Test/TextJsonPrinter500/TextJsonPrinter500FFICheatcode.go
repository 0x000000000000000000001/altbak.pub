// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextJsonPrinter500FFICheatcode

import (
	"strconv"
)

func m31imp_appendEsc(buf []byte, s string) []byte {
	buf = append(buf, '"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			buf = append(buf, '\\', '"')
		case '\\':
			buf = append(buf, '\\', '\\')
		case '\n':
			buf = append(buf, '\\', 'n')
		default:
			buf = append(buf, c)
		}
	}
	return append(buf, '"')
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		names := make([]string, n)
		for i := 0; i < n; i++ {
			if i%7 == 0 {
				names[i] = "item_" + strconv.Itoa(i) + `\"ok`
			} else {
				names[i] = "item_" + strconv.Itoa(i)
			}
		}
		return func(count int) int {
			buf := make([]byte, 0, 16384)
			buf = append(buf, '[')
			for i := 0; i < count; i++ {
				if i > 0 {
					buf = append(buf, ',')
				}
				buf = append(buf, `{"id":`...)
				buf = strconv.AppendInt(buf, int64(i), 10)
				buf = append(buf, `,"name":`...)
				buf = m31imp_appendEsc(buf, names[i])
				buf = append(buf, `,"active":`...)
				if i%2 == 0 {
					buf = append(buf, "true"...)
				} else {
					buf = append(buf, "false"...)
				}
				buf = append(buf, `,"tags":[`...)
				buf = strconv.AppendInt(buf, int64(i%5), 10)
				buf = append(buf, ',')
				buf = strconv.AppendInt(buf, int64((i*3)%11), 10)
				buf = append(buf, ',')
				if i%4 == 0 {
					buf = append(buf, "null"...)
				} else {
					buf = m31imp_appendEsc(buf, "std")
				}
				buf = append(buf, "]}"...)
			}
			buf = append(buf, ']')
			h := 0
			for i := 0; i < len(buf); i++ {
				h = (h*31 + int(buf[i])) % 1000003
			}
			return (len(buf)*17 + h) % 1000003
		}
	}
}
