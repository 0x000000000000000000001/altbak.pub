// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TypeclassGeneric2000FFICheatcode

import (
	"strconv"
)

type tgImp_val struct {
	tag  int
	b    bool
	a, c int
	s    string
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]tgImp_val, size)
		for i := range xs {
			switch i % 6 {
			case 0:
				xs[i] = tgImp_val{tag: 0}
			case 1:
				xs[i] = tgImp_val{tag: 1, b: i%2 == 0}
			case 2:
				xs[i] = tgImp_val{tag: 2, a: i * 7}
			case 3:
				xs[i] = tgImp_val{tag: 3, s: "str_" + strconv.Itoa(i%31)}
			case 4:
				xs[i] = tgImp_val{tag: 4, a: i, s: "p_" + strconv.Itoa(i%19)}
			default:
				xs[i] = tgImp_val{tag: 5, a: i, s: "n_" + strconv.Itoa(i%23), c: i * 3}
			}
		}
		return func(count int) int {
			acc := 0
			var buf [64]byte
			for i := 0; i+1 < count; i++ {
				x, y := xs[i], xs[i+1]
				c := x.tag - y.tag
				if c == 0 {
					switch x.tag {
					case 1:
						if x.b != y.b {
							if x.b {
								c = 1
							} else {
								c = -1
							}
						}
					case 2:
						c = x.a - y.a
					case 3:
						if x.s < y.s {
							c = -1
						} else if x.s > y.s {
							c = 1
						}
					case 4:
						if x.a != y.a {
							c = x.a - y.a
						} else if x.s < y.s {
							c = -1
						} else if x.s > y.s {
							c = 1
						}
					case 5:
						if x.a != y.a {
							c = x.a - y.a
						} else if x.s < y.s {
							c = -1
						} else if x.s > y.s {
							c = 1
						} else {
							c = x.c - y.c
						}
					}
				}
				eqBit, cmpBit := 0, 5
				if c < 0 {
					cmpBit = 2
				} else if c == 0 {
					eqBit, cmpBit = 1, 3
				}
				showLen := 0
				if i&3 == 0 {
					b := buf[:0]
					switch x.tag {
					case 0:
						showLen = 5
					case 1:
						if x.b {
							showLen = 12
						} else {
							showLen = 13
						}
					case 2:
						b = append(b, "(GInt "...)
						b = strconv.AppendInt(b, int64(x.a), 10)
						b = append(b, ')')
						showLen = len(b)
					case 3:
						showLen = 9 + len(x.s)
					case 4:
						b = append(b, "(GPair "...)
						b = strconv.AppendInt(b, int64(x.a), 10)
						b = append(b, " \""...)
						b = append(b, x.s...)
						b = append(b, "\")"...)
						showLen = len(b)
					default:
						b = append(b, "(GNode "...)
						b = strconv.AppendInt(b, int64(x.a), 10)
						b = append(b, " \""...)
						b = append(b, x.s...)
						b = append(b, "\" "...)
						b = strconv.AppendInt(b, int64(x.c), 10)
						b = append(b, ')')
						showLen = len(b)
					}
				}
				acc = (acc + eqBit + cmpBit + showLen) % 1000003
			}
			return acc
		}
	}
}
