// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumKMeans200FFICheatcode

import (
	"math"
)

func m28imp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		px := make([]float64, n)
		py := make([]float64, n)
		for i := 0; i < n; i++ {
			cl := i % 8
			px[i] = float64(cl%4)*10.0 + float64((i*37+11)%29-14)*0.25
			py[i] = float64(cl/4)*10.0 + float64((i*53+7)%29-14)*0.25
		}
		return func(count int) int {
			var cx, cy [8]float64
			for c := 0; c < 8; c++ {
				cx[c] = px[c*19]
				cy[c] = py[c*19]
			}
			for it := 0; it < 15; it++ {
				var sx, sy [8]float64
				var cnt [8]int
				for i := 0; i < count; i++ {
					x, y := px[i], py[i]
					best := 0
					bestD := 1.0e18
					for c := 0; c < 8; c++ {
						dx := x - cx[c]
						dy := y - cy[c]
						d := dx*dx + dy*dy
						if d < bestD {
							bestD = d
							best = c
						}
					}
					sx[best] += x
					sy[best] += y
					cnt[best]++
				}
				for c := 0; c < 8; c++ {
					if cnt[c] > 0 {
						inv := 1.0 / float64(cnt[c])
						cx[c] = sx[c] * inv
						cy[c] = sy[c] * inv
					}
				}
			}
			s := 0.0
			for c := 0; c < 8; c++ {
				s += cx[c]*float64(c+1) + cy[c]*2.0
			}
			return m28imp_mod(int(math.Floor(s*100.0))+1000003, 1000003)
		}
	}
}
