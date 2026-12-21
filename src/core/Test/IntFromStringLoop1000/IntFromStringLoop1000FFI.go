// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_IntFromStringLoop1000FFI

import (
	"strconv"
)

func ifslFFI_foldl[A, B any](f func(B) func(A) B, init B, xs []A) B {
	acc := init
	for _, x := range xs {
		acc = f(acc)(x)
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		samples := make([]string, n)
		for i := 0; i < n; i++ {
			switch i % 4 {
			case 0:
				samples[i] = strconv.Itoa(i*13 + 7)
			case 1:
				samples[i] = strconv.Itoa(-(i*7 + 3))
			case 2:
				samples[i] = "notanint" + strconv.Itoa(i)
			default:
				samples[i] = strconv.Itoa(i*5 + 11)
			}
		}
		return func(count int) int {
			return ifslFFI_foldl(func(acc int) func(string) int {
				return func(s string) int {
					if v, err := strconv.ParseInt(s, 10, 32); err == nil {
						return acc + int(v)
					}
					return acc - 1
				}
			}, 0, samples[:count])
		}
	}
}
