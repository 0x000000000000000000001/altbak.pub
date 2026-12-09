// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GeomRectSweep500FFICheatcode

import (
	"slices"
)

type m20imp_event struct {
	x, y1, y2, delta int32
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ev := make([]m20imp_event, n*2)
		for i := 0; i < n; i++ {
			x1 := int32((i*37 + 11) % 420)
			y1 := int32((i*53 + 7) % 420)
			w := int32(10 + (i*19+3)%70)
			h := int32(10 + (i*23+5)%70)
			ev[i*2] = m20imp_event{x: x1, y1: y1, y2: y1 + h, delta: 1}
			ev[i*2+1] = m20imp_event{x: x1 + w, y1: y1, y2: y1 + h, delta: -1}
		}
		sorted := make([]m20imp_event, n*2)
		return func(count int) int {
			m := count * 2
			if m > len(ev) {
				m = len(ev)
			}
			if len(sorted) < m {
				sorted = make([]m20imp_event, m)
			}
			work := sorted[:m]
			copy(work, ev[:m])
			slices.SortFunc(work, func(a, b m20imp_event) int {
				return int(a.x - b.x)
			})
			var cover [500]int32
			prevX := int32(0)
			active := 0
			area := 0
			for i := 0; i < m; i++ {
				e := work[i]
				area = (area + int(e.x-prevX)*active) % 1000003
				d := e.delta
				for y := e.y1; y < e.y2; y++ {
					c := cover[y]
					c2 := c + d
					cover[y] = c2
					if c == 0 && c2 > 0 {
						active++
					} else if c > 0 && c2 == 0 {
						active--
					}
				}
				prevX = e.x
			}
			return area
		}
	}
}
