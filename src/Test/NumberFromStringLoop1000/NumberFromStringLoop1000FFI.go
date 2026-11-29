// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumberFromStringLoop1000FFI

import (
	"math"
	"strconv"
)

func nfslFFI_foldl[A, B any](f func(B) func(A) B, init B, xs []A) B {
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
				samples[i] = strconv.Itoa(i%97) + ".25"
			case 1:
				samples[i] = "-" + strconv.Itoa((i%53)+1) + ".5"
			case 2:
				samples[i] = strconv.Itoa((i%9)+1) + ".5e2"
			default:
				samples[i] = "badnum" + strconv.Itoa(i)
			}
		}
		return func(count int) int {
			total := nfslFFI_foldl(func(acc float64) func(string) float64 {
				return func(s string) float64 {
					if v, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
						return acc + v
					}
					return acc - 1.0
				}
			}, 0.0, samples[:count])
			return int(math.Floor(total * 100.0))
		}
	}
}
