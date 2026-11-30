// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TypeclassPolyDispatch10000FFI

import (
	"math"
)

type tpdFFI_pair struct{ x, y int }

func tpdFFI_polyStep[T any](ge func(T, T) bool, add, mul func(T, T) T, zero, one T, toInt func(T) int, thr T, xs []T) int {
	acc := zero
	for _, x := range xs {
		if ge(x, thr) {
			acc = add(acc, x)
		} else {
			acc = add(mul(acc, one), x)
		}
	}
	return toInt(acc) % 1000003
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		ints := make([]int, size)
		nums := make([]float64, size)
		pairs := make([]tpdFFI_pair, size)
		for i := 0; i < size; i++ {
			ints[i] = (i*13 + 5) % 97
			a := 0.5
			if i%2 == 0 {
				a = 1.5
			}
			b := 0.25
			if i%5 == 0 {
				b = 2.0
			}
			nums[i] = a + b
			pairs[i] = tpdFFI_pair{i % 53, (i * 7) % 41}
		}
		return func(count int) int {
			s1 := tpdFFI_polyStep(func(a, b int) bool { return a >= b }, func(a, b int) int { return a + b }, func(a, b int) int { return a * b }, 0, 1, func(x int) int { return x }, 40, ints[:count])
			s2 := tpdFFI_polyStep(func(a, b float64) bool { return a >= b }, func(a, b float64) float64 { return a + b }, func(a, b float64) float64 { return a * b }, 0, 1, func(x float64) int { return int(math.Floor(x)) }, 1.0, nums[:count])
			s3 := tpdFFI_polyStep(func(a, b int) bool { return a >= b }, func(a, b int) int { return a + b }, func(a, b int) int { return a * b }, 0, 1, func(x int) int { return x }, 40, ints[:count])
			s4 := tpdFFI_polyStep(
				func(a, b tpdFFI_pair) bool {
					if a.x != b.x {
						return a.x > b.x
					}
					return a.y >= b.y
				},
				func(a, b tpdFFI_pair) tpdFFI_pair { return tpdFFI_pair{(a.x + b.x) % 1000003, (a.y + b.y) % 1000003} },
				func(a, b tpdFFI_pair) tpdFFI_pair { return tpdFFI_pair{(a.x * b.x) % 1000003, (a.y * b.y) % 1000003} },
				tpdFFI_pair{0, 0}, tpdFFI_pair{1, 1}, func(p tpdFFI_pair) int { return p.x + p.y }, tpdFFI_pair{20, 10}, pairs[:count],
			)
			return (s1 + s2 + s3 + s4) % 1000003
		}
	}
}
