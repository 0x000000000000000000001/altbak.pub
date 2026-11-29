// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_RecordMergeShow1000FFICheatcode

import (
	"strconv"
	"strings"
)

type rmsCC_Left struct { a int; b string; c bool }
type rmsCC_Right struct { d int; e string; f int }
type rmsCC_Merged struct { a int; b string; c bool; d int; e string; f int }

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		l := rmsCC_Left{1, "hello", true}
		r := rmsCC_Right{42, "world", 7}
		return func(count int) int {
			var b strings.Builder
			acc := 0
			for i := 0; i < count; i++ {
				m := rmsCC_Merged{l.a + i, l.b, l.c, r.d, r.e, r.f + i}
				b.Reset()
				b.Grow(64)
				b.WriteString("{ a: ")
				b.WriteString(strconv.Itoa(m.a))
				b.WriteString(`, b: "`)
				b.WriteString(m.b)
				b.WriteString(`", c: `)
				b.WriteString(strconv.FormatBool(m.c))
				b.WriteString(", d: ")
				b.WriteString(strconv.Itoa(m.d))
				b.WriteString(`, e: "`)
				b.WriteString(m.e)
				b.WriteString(`", f: `)
				b.WriteString(strconv.Itoa(m.f))
				b.WriteString(" }")
				acc += b.Len()
			}
			return acc
		}
	}
}
