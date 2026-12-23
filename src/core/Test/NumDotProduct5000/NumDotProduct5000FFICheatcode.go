// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumDotProduct5000FFICheatcode

import (
	"math"
)

func m26imp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m26imp_dotNorm(a, b []float64) float64 {
	dot, sx, sy := 0.0, 0.0, 0.0
	if len(a) > 0 && len(b) >= len(a) {
		_ = b[len(a)-1]
		for i, av := range a {
			bv := b[i]
			dot += av * bv
			sx += av * av
			sy += bv * bv
		}
	}
	return dot/(math.Sqrt(sx)*math.Sqrt(sy)+1.0) + dot*0.001
}

func m26imp_taxed(rate float64, a []float64) float64 {
	acc := 0.0
	for _, av := range a {
		acc += av*rate + 0.25
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		xs := make([]float64, n)
		ys := make([]float64, n)
		for i := 0; i < n; i++ {
			xs[i] = float64((i*17+3)%97)*0.125 + 0.5
			ys[i] = float64((i*31+7)%89)*0.125 + 0.25
		}
		return func(count int) int {
			a := xs[:count]
			b := ys[:count]
			r1 := m26imp_dotNorm(a, b)
			r2 := m26imp_dotNorm(b, a)
			r3 := m26imp_taxed(1.07, a) + m26imp_taxed(1.13, b)
			return m26imp_mod(int(math.Floor((r1+r2+r3*0.01)*100.0)), 1000003)
		}
	}
}
