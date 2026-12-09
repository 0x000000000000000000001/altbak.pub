// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumMatMul24FFI

import (
	"math"
)

func m30fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m30fp_runST(f func() float64) float64 { return f() }

func m30fp_peekNum(idx int, arr []float64) float64 {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0.0
}

func m30fp_pokeNum(idx int, val float64, arr []float64) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m30fp_jLoop(j, n, rowI, rowK int, aik float64, b, c []float64) {
	if j >= n {
		return
	}
	old := m30fp_peekNum(rowI+j, c)
	m30fp_pokeNum(rowI+j, old+aik*m30fp_peekNum(rowK+j, b), c)
	m30fp_jLoop(j+1, n, rowI, rowK, aik, b, c)
}

func m30fp_kLoop(i, k, n, rowI int, a, b, c []float64) {
	if k >= n {
		return
	}
	aik := m30fp_peekNum(rowI+k, a)
	m30fp_jLoop(0, n, rowI, k*n, aik, b, c)
	m30fp_kLoop(i, k+1, n, rowI, a, b, c)
}

func m30fp_iLoop(i, n int, a, b, c []float64) {
	if i >= n {
		return
	}
	m30fp_kLoop(i, 0, n, i*n, a, b, c)
	m30fp_iLoop(i+1, n, a, b, c)
}

func m30fp_sumMat(total int, c []float64) float64 {
	acc := 0.0
	for idx := 0; idx < total; idx++ {
		acc += m30fp_peekNum(idx, c)
	}
	return acc
}

func m30fp_matMul(n int, a, b []float64) float64 {
	return m30fp_runST(func() float64 {
		c := make([]float64, n*n)
		m30fp_iLoop(0, n, a, b, c)
		return m30fp_sumMat(n*n, c)
	})
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		total := n * n
		a := make([]float64, total)
		b := make([]float64, total)
		for i := 0; i < total; i++ {
			a[i] = float64(m30fp_mod(i*13+5, 23)) * 0.25
			b[i] = float64(m30fp_mod(i*19+7, 29)) * 0.25
		}
		return func(count int) int {
			ct := count * count
			s := m30fp_matMul(count, a[:ct], b[:ct])
			return m30fp_mod(int(math.Floor(s*10.0)), 1000003)
		}
	}
}
