// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumberMathChain10000FFI

import (
	"math"
)

func nmcFFI_step(i int, acc float64) float64 {
	x := float64(i)*0.001 + 1.0
	return acc + math.Sqrt(math.Abs(math.Sin(x))+math.Abs(math.Cos(x))+1.0)
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			acc := 0.0
			for i := 0; i < count; i++ {
				acc = nmcFFI_step(i, acc)
			}
			return int(math.Floor(acc * 100.0))
		}
	}
}
