// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumberShowLoop1000FFI

import (
	"strconv"
	"strings"
)

func nslFFI_show(x float64) string {
	s := strconv.FormatFloat(x, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		return s + ".0"
	}
	return s
}

func nslFFI_foldl[A, B any](f func(B) func(A) B, init B, xs []A) B {
	acc := init
	for _, x := range xs {
		acc = f(acc)(x)
	}
	return acc
}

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
			return nslFFI_foldl(func(acc int) func(float64) int {
				return func(x float64) int { return acc + len(nslFFI_show(x)) }
			}, 0, nums[:count])
		}
	}
}
