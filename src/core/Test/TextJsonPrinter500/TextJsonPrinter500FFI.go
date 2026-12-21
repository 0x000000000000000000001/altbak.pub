// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextJsonPrinter500FFI

import (
	"strconv"
	"strings"
)

type m31fp_Json interface{ m31fp_isJson() }
type m31fp_JNull struct{}
type m31fp_JBool struct{ b bool }
type m31fp_JInt struct{ n int }
type m31fp_JStr struct{ s string }
type m31fp_JArr struct{ xs []m31fp_Json }
type m31fp_Field struct {
	k string
	v m31fp_Json
}
type m31fp_JObj struct{ kvs []m31fp_Field }

func (*m31fp_JNull) m31fp_isJson() {}
func (*m31fp_JBool) m31fp_isJson() {}
func (*m31fp_JInt) m31fp_isJson()  {}
func (*m31fp_JStr) m31fp_isJson()  {}
func (*m31fp_JArr) m31fp_isJson()  {}
func (*m31fp_JObj) m31fp_isJson()  {}

func m31fp_escapeStr(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func m31fp_printJson(j m31fp_Json) string {
	switch v := j.(type) {
	case *m31fp_JNull:
		return "null"
	case *m31fp_JBool:
		if v.b {
			return "true"
		}
		return "false"
	case *m31fp_JInt:
		return strconv.Itoa(v.n)
	case *m31fp_JStr:
		return m31fp_escapeStr(v.s)
	case *m31fp_JArr:
		parts := make([]string, len(v.xs))
		for i, x := range v.xs {
			parts[i] = m31fp_printJson(x)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case *m31fp_JObj:
		parts := make([]string, len(v.kvs))
		for i, kv := range v.kvs {
			parts[i] = m31fp_escapeStr(kv.k) + ":" + m31fp_printJson(kv.v)
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return ""
}

func m31fp_mkItem(i int) m31fp_Json {
	name := "item_" + strconv.Itoa(i)
	if i%7 == 0 {
		name += `\"ok`
	}
	var third m31fp_Json
	if i%4 == 0 {
		third = &m31fp_JNull{}
	} else {
		third = &m31fp_JStr{"std"}
	}
	return &m31fp_JObj{
		kvs: []m31fp_Field{
			{k: "id", v: &m31fp_JInt{i}},
			{k: "name", v: &m31fp_JStr{name}},
			{k: "active", v: &m31fp_JBool{i%2 == 0}},
			{k: "tags", v: &m31fp_JArr{xs: []m31fp_Json{
				&m31fp_JInt{i % 5},
				&m31fp_JInt{(i * 3) % 11},
				third,
			}}},
		},
	}
}

func m31fp_hashStr(s string) int {
	acc := 0
	for i := 0; i < len(s); i++ {
		acc = (acc*31 + int(s[i])) % 1000003
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		items := make([]m31fp_Json, n)
		for i := 0; i < n; i++ {
			items[i] = m31fp_mkItem(i)
		}
		doc := &m31fp_JArr{xs: items}
		return func(_ int) int {
			out := m31fp_printJson(doc)
			return (len(out)*17 + m31fp_hashStr(out)) % 1000003
		}
	}
}
