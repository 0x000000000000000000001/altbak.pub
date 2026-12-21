// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumKMeans200FFI

import (
	"math"
)

type m28fp_pt struct {
	x, y float64
}

func m28fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m28fp_runST(f func() float64) float64 { return f() }

func m28fp_atPt(i int, arr []m28fp_pt) m28fp_pt {
	if i >= 0 && i < len(arr) {
		return arr[i]
	}
	return m28fp_pt{}
}

func m28fp_peekNum(i int, arr []float64) float64 {
	if i >= 0 && i < len(arr) {
		return arr[i]
	}
	return 0.0
}

func m28fp_pokeNum(i int, v float64, arr []float64) {
	if i >= 0 && i < len(arr) {
		arr[i] = v
	}
}

func m28fp_peekInt(i int, arr []int) int {
	if i >= 0 && i < len(arr) {
		return arr[i]
	}
	return 0
}

func m28fp_pokeInt(i, v int, arr []int) {
	if i >= 0 && i < len(arr) {
		arr[i] = v
	}
}

func m28fp_resetAcc(c, k int, sx, sy []float64, cnt []int) {
	if c >= k {
		return
	}
	m28fp_pokeNum(c, 0.0, sx)
	m28fp_pokeNum(c, 0.0, sy)
	m28fp_pokeInt(c, 0, cnt)
	m28fp_resetAcc(c+1, k, sx, sy, cnt)
}

func m28fp_findNearest(c, k int, px, py float64, bestC int, bestD float64, cx, cy []float64) int {
	if c >= k {
		return bestC
	}
	mx := m28fp_peekNum(c, cx)
	my := m28fp_peekNum(c, cy)
	dx := px - mx
	dy := py - my
	d := dx*dx + dy*dy
	if d < bestD {
		return m28fp_findNearest(c+1, k, px, py, c, d, cx, cy)
	}
	return m28fp_findNearest(c+1, k, px, py, bestC, bestD, cx, cy)
}

func m28fp_assignAll(i, n, k int, pts []m28fp_pt, cx, cy, sx, sy []float64, cnt []int) {
	if i >= n {
		return
	}
	p := m28fp_atPt(i, pts)
	best := m28fp_findNearest(0, k, p.x, p.y, 0, 1.0e18, cx, cy)
	oldX := m28fp_peekNum(best, sx)
	oldY := m28fp_peekNum(best, sy)
	oldC := m28fp_peekInt(best, cnt)
	m28fp_pokeNum(best, oldX+p.x, sx)
	m28fp_pokeNum(best, oldY+p.y, sy)
	m28fp_pokeInt(best, oldC+1, cnt)
	m28fp_assignAll(i+1, n, k, pts, cx, cy, sx, sy, cnt)
}

func m28fp_updateCentroids(c, k int, cx, cy, sx, sy []float64, cnt []int) {
	if c >= k {
		return
	}
	count := m28fp_peekInt(c, cnt)
	if count > 0 {
		ax := m28fp_peekNum(c, sx)
		ay := m28fp_peekNum(c, sy)
		inv := 1.0 / float64(count)
		m28fp_pokeNum(c, ax*inv, cx)
		m28fp_pokeNum(c, ay*inv, cy)
	}
	m28fp_updateCentroids(c+1, k, cx, cy, sx, sy, cnt)
}

func m28fp_iterLoop(it, maxIt, n, k int, pts []m28fp_pt, cx, cy, sx, sy []float64, cnt []int) {
	if it >= maxIt {
		return
	}
	m28fp_resetAcc(0, k, sx, sy, cnt)
	m28fp_assignAll(0, n, k, pts, cx, cy, sx, sy, cnt)
	m28fp_updateCentroids(0, k, cx, cy, sx, sy, cnt)
	m28fp_iterLoop(it+1, maxIt, n, k, pts, cx, cy, sx, sy, cnt)
}

func m28fp_sumCentroids(c, k int, acc float64, cx, cy []float64) float64 {
	if c >= k {
		return acc
	}
	mx := m28fp_peekNum(c, cx)
	my := m28fp_peekNum(c, cy)
	return m28fp_sumCentroids(c+1, k, acc+mx*float64(c+1)+my*2.0, cx, cy)
}

func m28fp_kmeans(k, iters int, pts []m28fp_pt) float64 {
	return m28fp_runST(func() float64 {
		n := len(pts)
		cx := make([]float64, k)
		cy := make([]float64, k)
		for i := 0; i < k; i++ {
			p := m28fp_atPt(i*19, pts)
			cx[i] = p.x
			cy[i] = p.y
		}
		sx := make([]float64, k)
		sy := make([]float64, k)
		cnt := make([]int, k)
		m28fp_iterLoop(0, iters, n, k, pts, cx, cy, sx, sy, cnt)
		return m28fp_sumCentroids(0, k, 0.0, cx, cy)
	})
}

func m28fp_mkPoints(n int) []m28fp_pt {
	pts := make([]m28fp_pt, n)
	for i := 0; i < n; i++ {
		cluster := m28fp_mod(i, 8)
		bx := float64(m28fp_mod(cluster, 4)) * 10.0
		by := float64(cluster/4) * 10.0
		jx := float64(m28fp_mod(i*37+11, 29)-14) * 0.25
		jy := float64(m28fp_mod(i*53+7, 29)-14) * 0.25
		pts[i] = m28fp_pt{x: bx + jx, y: by + jy}
	}
	return pts
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		pts0 := m28fp_mkPoints(n)
		return func(count int) int {
			s := m28fp_kmeans(8, 15, pts0[:count])
			return m28fp_mod(int(math.Floor(s*100.0))+1000003, 1000003)
		}
	}
}
