// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumMatMul24FFICheatcode

import (
	"math"
)

func m30imp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		total := n * n
		a := make([]float64, total)
		b := make([]float64, total)
		for i := 0; i < total; i++ {
			a[i] = float64((i*13+5)%23) * 0.25
			b[i] = float64((i*19+7)%29) * 0.25
		}
		c := make([]float64, total)
		return func(count int) int {
			ct := count * count
			if ct > len(c) {
				c = make([]float64, ct)
			}
			clear(c[:ct])
			for i := 0; i < count; i++ {
				rowI := i * count
				cRow := c[rowI : rowI+count]
				for k := 0; k < count; k++ {
					aik := a[rowI+k]
					bRow := b[k*count : k*count+count]
					for j, bv := range bRow {
						cRow[j] += aik * bv
					}
				}
			}
			s := 0.0
			for _, v := range c[:ct] {
				s += v
			}
			return m30imp_mod(int(math.Floor(s*10.0)), 1000003)
		}
	}
}
