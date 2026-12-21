// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextMarkdownRender200FFICheatcode

import (
	"strconv"
)

func m34imp_mkDoc(n int) string {
	buf := make([]byte, 0, n*64)
	for i := 0; i < n; i++ {
		if i > 0 {
			buf = append(buf, '\n')
		}
		switch i % 5 {
		case 0:
			buf = append(buf, "# Section "...)
			buf = strconv.AppendInt(buf, int64(i), 10)
			buf = append(buf, " with `code_"...)
			buf = strconv.AppendInt(buf, int64(i), 10)
			buf = append(buf, '`')
		case 1:
			buf = append(buf, "## Sub **bold"...)
			buf = strconv.AppendInt(buf, int64(i), 10)
			buf = append(buf, "** item"...)
		case 2:
			buf = append(buf, "- bullet `k"...)
			buf = strconv.AppendInt(buf, int64(i), 10)
			buf = append(buf, "` and **val"...)
			buf = strconv.AppendInt(buf, int64(i), 10)
			buf = append(buf, "**"...)
		case 3:
			buf = append(buf, "### Note "...)
			buf = strconv.AppendInt(buf, int64(i), 10)
		default:
			buf = append(buf, "Plain text line "...)
			buf = strconv.AppendInt(buf, int64(i), 10)
			buf = append(buf, " with `inline` and **emphasis** end."...)
		}
	}
	return string(buf)
}

func m34imp_renderInlines(buf []byte, s string) []byte {
	n := len(s)
	for i := 0; i < n; {
		if s[i] == '`' {
			e := i + 1
			for e < n && s[e] != '`' {
				e++
			}
			buf = append(buf, "<code>"...)
			buf = append(buf, s[i+1:e]...)
			buf = append(buf, "</code>"...)
			i = e + 1
		} else if s[i] == '*' && i+1 < n && s[i+1] == '*' {
			e := i + 2
			for e < n && s[e] != '*' {
				e++
			}
			buf = append(buf, "<strong>"...)
			buf = append(buf, s[i+2:e]...)
			buf = append(buf, "</strong>"...)
			i = e + 2
		} else {
			start := i
			i++
			for i < n && s[i] != '`' && !(s[i] == '*' && i+1 < n && s[i+1] == '*') {
				i++
			}
			buf = append(buf, s[start:i]...)
		}
	}
	return buf
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		doc := m34imp_mkDoc(n)
		return func(_ int) int {
			buf := make([]byte, 0, 16384)
			p := 0
			dlen := len(doc)
			first := true
			for p < dlen {
				ls := p
				for p < dlen && doc[p] != '\n' {
					p++
				}
				line := doc[ls:p]
				if !first {
					buf = append(buf, '\n')
				}
				first = false
				llen := len(line)
				if llen >= 3 && line[0] == '#' && line[1] == '#' && line[2] == '#' {
					buf = append(buf, "<h3>"...)
					if llen > 4 {
						buf = m34imp_renderInlines(buf, line[4:])
					}
					buf = append(buf, "</h3>"...)
				} else if llen >= 2 && line[0] == '#' && line[1] == '#' {
					buf = append(buf, "<h2>"...)
					if llen > 3 {
						buf = m34imp_renderInlines(buf, line[3:])
					}
					buf = append(buf, "</h2>"...)
				} else if llen >= 1 && line[0] == '#' {
					buf = append(buf, "<h1>"...)
					if llen > 2 {
						buf = m34imp_renderInlines(buf, line[2:])
					}
					buf = append(buf, "</h1>"...)
				} else if llen >= 2 && line[0] == '-' && line[1] == ' ' {
					buf = append(buf, "<li>"...)
					buf = m34imp_renderInlines(buf, line[2:])
					buf = append(buf, "</li>"...)
				} else {
					buf = append(buf, "<p>"...)
					buf = m34imp_renderInlines(buf, line)
					buf = append(buf, "</p>"...)
				}
				if p < dlen && doc[p] == '\n' {
					p++
				}
			}
			h := 0
			for i := 0; i < len(buf); i++ {
				h = (h*31 + int(buf[i])) % 1000003
			}
			return (len(buf)*13 + h) % 1000003
		}
	}
}
