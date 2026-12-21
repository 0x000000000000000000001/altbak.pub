// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumDotProduct5000FFI

import (
	"math"
)

type m26fp_dotAcc struct {
	dot, sx, sy float64
}

func m26fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m26fp_at(xs []float64, i int) float64 {
	if i >= 0 && i < len(xs) {
		return xs[i]
	}
	return 0.0
}

func m26fp_dotStep(acc m26fp_dotAcc, a, b float64) m26fp_dotAcc {
	return m26fp_dotAcc{
		dot: acc.dot + a*b,
		sx:  acc.sx + a*a,
		sy:  acc.sy + b*b,
	}
}

func m26fp_dotAndNorm(xs, ys []float64) float64 {
	n := len(xs)
	acc := m26fp_dotAcc{}
	for i := 0; i < n; i++ {
		acc = m26fp_dotStep(acc, m26fp_at(xs, i), m26fp_at(ys, i))
	}
	return acc.dot/(math.Sqrt(acc.sx)*math.Sqrt(acc.sy)+1.0) + acc.dot*0.001
}

func m26fp_taxStep(rate, acc, a float64) float64 {
	return acc + a*rate + 0.25
}

func m26fp_taxedSum(rate float64, xs []float64) float64 {
	n := len(xs)
	acc := 0.0
	for i := 0; i < n; i++ {
		acc = m26fp_taxStep(rate, acc, m26fp_at(xs, i))
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		xs := make([]float64, n)
		ys := make([]float64, n)
		for i := 0; i < n; i++ {
			xs[i] = float64(m26fp_mod(i*17+3, 97))*0.125 + 0.5
			ys[i] = float64(m26fp_mod(i*31+7, 89))*0.125 + 0.25
		}
		return func(count int) int {
			a := xs[:count]
			b := ys[:count]
			r1 := m26fp_dotAndNorm(a, b)
			r2 := m26fp_dotAndNorm(b, a)
			r3 := m26fp_taxedSum(1.07, a) + m26fp_taxedSum(1.13, b)
			return m26fp_mod(int(math.Floor((r1+r2+r3*0.01)*100.0)), 1000003)
		}
	}
}
