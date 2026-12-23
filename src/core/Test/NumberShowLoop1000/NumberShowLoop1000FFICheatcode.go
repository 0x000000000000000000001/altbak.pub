// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumberShowLoop1000FFICheatcode

import (
	"strconv"
)

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		nums := make([]float64, n)
		for i := 0; i < n; i++ {
			switch i % 4 {
			case 0:
				nums[i] = float64(i%97) + 0.25
			case 1:
				nums[i] = -(float64((i%53)+1) + 0.5)
			case 2:
				nums[i] = float64((i % 89) + 1)
			default:
				nums[i] = float64(i%41) + 0.75
			}
		}
		return func(count int) int {
			var buf [64]byte
			acc := 0
			for i := 0; i < count; i++ {
				b := strconv.AppendFloat(buf[:0], nums[i], 'g', -1, 64)
				hasDot := false
				for _, c := range b {
					if c == '.' || c == 'e' || c == 'E' {
						hasDot = true
						break
					}
				}
				if !hasDot {
					b = append(b, '.', '0')
				}
				acc += len(b)
			}
			return acc
		}
	}
}
