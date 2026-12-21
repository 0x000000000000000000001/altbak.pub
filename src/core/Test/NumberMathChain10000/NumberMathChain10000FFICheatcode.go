// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumberMathChain10000FFICheatcode

import (
	"math"
)

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			acc := 0.0
			for i := 0; i < count; i++ {
				x := float64(i)*0.001 + 1.0
				acc += math.Sqrt(math.Abs(math.Sin(x)) + math.Abs(math.Cos(x)) + 1.0)
			}
			return int(math.Floor(acc * 100.0))
		}
	}
}
