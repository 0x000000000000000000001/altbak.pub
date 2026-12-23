// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextMarkdownRender200FFI

import (
	"strconv"
	"strings"
)

type m34fp_Inline interface{ m34fp_isInline() }
type m34fp_Plain struct{ s string }
type m34fp_Code struct{ s string }
type m34fp_Bold struct{ s string }

func (*m34fp_Plain) m34fp_isInline() {}
func (*m34fp_Code) m34fp_isInline()  {}
func (*m34fp_Bold) m34fp_isInline()  {}

type m34fp_Block interface{ m34fp_isBlock() }
type m34fp_Heading struct {
	lvl int
	xs  []m34fp_Inline
}
type m34fp_ListItem struct{ xs []m34fp_Inline }
type m34fp_Paragraph struct{ xs []m34fp_Inline }

func (*m34fp_Heading) m34fp_isBlock()   {}
func (*m34fp_ListItem) m34fp_isBlock()  {}
func (*m34fp_Paragraph) m34fp_isBlock() {}

func m34fp_findChar(s string, ch byte, i, n int) int {
	for i < n {
		if s[i] == ch {
			return i
		}
		i++
	}
	return n
}

func m34fp_parseInlines(s string) []m34fp_Inline {
	n := len(s)
	var acc []m34fp_Inline
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			acc = append(acc, &m34fp_Plain{buf.String()})
			buf.Reset()
		}
	}
	for i := 0; i < n; {
		if s[i] == '`' {
			end := m34fp_findChar(s, '`', i+1, n)
			flush()
			acc = append(acc, &m34fp_Code{s[i+1 : end]})
			i = end + 1
		} else if s[i] == '*' && i+1 < n && s[i+1] == '*' {
			end := m34fp_findChar(s, '*', i+2, n)
			flush()
			acc = append(acc, &m34fp_Bold{s[i+2 : end]})
			i = end + 2
		} else {
			buf.WriteByte(s[i])
			i++
		}
	}
	flush()
	return acc
}

func m34fp_drop(k int, s string) string {
	if k >= len(s) {
		return ""
	}
	return s[k:]
}

func m34fp_parseLine(line string) m34fp_Block {
	if len(line) >= 3 && line[:3] == "###" {
		return &m34fp_Heading{lvl: 3, xs: m34fp_parseInlines(m34fp_drop(4, line))}
	}
	if len(line) >= 2 && line[:2] == "##" {
		return &m34fp_Heading{lvl: 2, xs: m34fp_parseInlines(m34fp_drop(3, line))}
	}
	if len(line) >= 1 && line[0] == '#' {
		return &m34fp_Heading{lvl: 1, xs: m34fp_parseInlines(m34fp_drop(2, line))}
	}
	if len(line) >= 2 && line[:2] == "- " {
		return &m34fp_ListItem{xs: m34fp_parseInlines(m34fp_drop(2, line))}
	}
	return &m34fp_Paragraph{xs: m34fp_parseInlines(line)}
}

func m34fp_renderInline(in m34fp_Inline) string {
	switch v := in.(type) {
	case *m34fp_Plain:
		return v.s
	case *m34fp_Code:
		return "<code>" + v.s + "</code>"
	case *m34fp_Bold:
		return "<strong>" + v.s + "</strong>"
	}
	return ""
}

func m34fp_renderInlines(xs []m34fp_Inline) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = m34fp_renderInline(x)
	}
	return strings.Join(parts, "")
}

func m34fp_renderBlock(b m34fp_Block) string {
	switch v := b.(type) {
	case *m34fp_Heading:
		tag := "h" + strconv.Itoa(v.lvl)
		return "<" + tag + ">" + m34fp_renderInlines(v.xs) + "</" + tag + ">"
	case *m34fp_ListItem:
		return "<li>" + m34fp_renderInlines(v.xs) + "</li>"
	case *m34fp_Paragraph:
		return "<p>" + m34fp_renderInlines(v.xs) + "</p>"
	}
	return ""
}

func m34fp_hashStr(s string) int {
	acc := 0
	for i := 0; i < len(s); i++ {
		acc = (acc*31 + int(s[i])) % 1000003
	}
	return acc
}

func m34fp_mkDoc(n int) string {
	lines := make([]string, n)
	for i := 0; i < n; i++ {
		si := strconv.Itoa(i)
		switch i % 5 {
		case 0:
			lines[i] = "# Section " + si + " with `code_" + si + "`"
		case 1:
			lines[i] = "## Sub **bold" + si + "** item"
		case 2:
			lines[i] = "- bullet `k" + si + "` and **val" + si + "**"
		case 3:
			lines[i] = "### Note " + si
		default:
			lines[i] = "Plain text line " + si + " with `inline` and **emphasis** end."
		}
	}
	return strings.Join(lines, "\n")
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		doc := m34fp_mkDoc(n)
		return func(_ int) int {
			lines := strings.Split(doc, "\n")
			rendered := make([]string, len(lines))
			for i, line := range lines {
				rendered[i] = m34fp_renderBlock(m34fp_parseLine(line))
			}
			html := strings.Join(rendered, "\n")
			return (len(html)*13 + m34fp_hashStr(html)) % 1000003
		}
	}
}
