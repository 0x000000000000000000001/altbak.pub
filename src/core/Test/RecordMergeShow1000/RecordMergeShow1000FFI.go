// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_RecordMergeShow1000FFI

import (
	"strconv"
)

type rmsFFI_Left struct { a int; b string; c bool }
type rmsFFI_Right struct { d int; e string; f int }
type rmsFFI_Merged struct { a int; b string; c bool; d int; e string; f int }

func rmsFFI_merge(l rmsFFI_Left, r rmsFFI_Right) rmsFFI_Merged {
	return rmsFFI_Merged{l.a, l.b, l.c, r.d, r.e, r.f}
}

func rmsFFI_show(m rmsFFI_Merged) string {
	return "{ a: " + strconv.Itoa(m.a) + ", b: " + strconv.Quote(m.b) +
		", c: " + strconv.FormatBool(m.c) + ", d: " + strconv.Itoa(m.d) +
		", e: " + strconv.Quote(m.e) + ", f: " + strconv.Itoa(m.f) + " }"
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		l := rmsFFI_Left{1, "hello", true}
		r := rmsFFI_Right{42, "world", 7}
		return func(count int) int {
			acc := 0
			for i := 0; i < count; i++ {
				merged := rmsFFI_merge(rmsFFI_Left{l.a + i, l.b, l.c}, rmsFFI_Right{r.d, r.e, r.f + i})
				acc += len(rmsFFI_show(merged))
			}
			return acc
		}
	}
}
