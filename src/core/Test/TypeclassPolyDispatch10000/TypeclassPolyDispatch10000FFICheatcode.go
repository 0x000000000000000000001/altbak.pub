// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TypeclassPolyDispatch10000FFICheatcode

import (
	"math"
)

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		ints := make([]int, size)
		nums := make([]float64, size)
		px := make([]int, size)
		py := make([]int, size)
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
			px[i] = i % 53
			py[i] = (i * 7) % 41
		}
		return func(count int) int {
			s1, s3, sx, sy := 0, 0, 0, 0
			s2 := 0.0
			for i := 0; i < count; i++ {
				s1 += ints[i]
				s2 += nums[i]
				s3 += ints[i]
				sx = (sx + px[i]) % 1000003
				sy = (sy + py[i]) % 1000003
			}
			return ((s1 % 1000003) + (int(math.Floor(s2)) % 1000003) + (s3 % 1000003) + ((sx + sy) % 1000003)) % 1000003
		}
	}
}
