// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TypeclassGeneric2000FFI

import (
	"strconv"
)

type tgFFI_val struct {
	tag  int
	b    bool
	a, c int
	s    string
}

func tgFFI_cmp(x, y tgFFI_val) int {
	if x.tag != y.tag {
		if x.tag < y.tag {
			return -1
		}
		return 1
	}
	switch x.tag {
	case 0:
		return 0
	case 1:
		if x.b == y.b {
			return 0
		}
		if x.b {
			return 1
		}
		return -1
	case 2:
		return x.a - y.a
	case 3:
		if x.s < y.s {
			return -1
		}
		if x.s > y.s {
			return 1
		}
		return 0
	case 4:
		if x.a != y.a {
			return x.a - y.a
		}
		if x.s < y.s {
			return -1
		}
		if x.s > y.s {
			return 1
		}
		return 0
	default:
		if x.a != y.a {
			return x.a - y.a
		}
		if x.s < y.s {
			return -1
		}
		if x.s > y.s {
			return 1
		}
		return x.c - y.c
	}
}

func tgFFI_show(x tgFFI_val) string {
	switch x.tag {
	case 0:
		return "GNull"
	case 1:
		if x.b {
			return "(GBool true)"
		}
		return "(GBool false)"
	case 2:
		return "(GInt " + strconv.Itoa(x.a) + ")"
	case 3:
		return "(GStr \"" + x.s + "\")"
	case 4:
		return "(GPair " + strconv.Itoa(x.a) + " \"" + x.s + "\")"
	default:
		return "(GNode " + strconv.Itoa(x.a) + " \"" + x.s + "\" " + strconv.Itoa(x.c) + ")"
	}
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]tgFFI_val, size)
		for i := range xs {
			switch i % 6 {
			case 0:
				xs[i] = tgFFI_val{tag: 0}
			case 1:
				xs[i] = tgFFI_val{tag: 1, b: i%2 == 0}
			case 2:
				xs[i] = tgFFI_val{tag: 2, a: i * 7}
			case 3:
				xs[i] = tgFFI_val{tag: 3, s: "str_" + strconv.Itoa(i%31)}
			case 4:
				xs[i] = tgFFI_val{tag: 4, a: i, s: "p_" + strconv.Itoa(i%19)}
			default:
				xs[i] = tgFFI_val{tag: 5, a: i, s: "n_" + strconv.Itoa(i%23), c: i * 3}
			}
		}
		return func(count int) int {
			acc := 0
			for i := 0; i+1 < count; i++ {
				a, b := xs[i], xs[i+1]
				c := tgFFI_cmp(a, b)
				eqBit := 0
				cmpBit := 5
				if c < 0 {
					cmpBit = 2
				} else if c == 0 {
					eqBit = 1
					cmpBit = 3
				}
				showLen := 0
				if i%4 == 0 {
					showLen = len(tgFFI_show(a))
				}
				acc = (acc + eqBit + cmpBit + showLen) % 1000003
			}
			return acc
		}
	}
}
