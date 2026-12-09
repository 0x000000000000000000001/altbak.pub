// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GeomRectSweep500FFI

import (
	"slices"
)

type m20fp_event struct {
	x, y1, y2, delta int
}

func m20fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m20fp_peekOr(idx int, arr []int) int {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return arr[idx]
}

func m20fp_updateRange(y, yEnd, delta, active int, cover []int) int {
	if y >= yEnd {
		return active
	}
	c := m20fp_peekOr(y, cover)
	c2 := c + delta
	cover[y] = c2
	active2 := active
	if c == 0 && c2 > 0 {
		active2 = active + 1
	} else if c > 0 && c2 == 0 {
		active2 = active - 1
	}
	return m20fp_updateRange(y+1, yEnd, delta, active2, cover)
}

func m20fp_go(i, n, prevX, active, area int, sorted []m20fp_event, cover []int) int {
	if i >= n {
		return area
	}
	ev := sorted[i]
	dx := ev.x - prevX
	area2 := m20fp_mod(area+dx*active, 1000003)
	active2 := m20fp_updateRange(ev.y1, ev.y2, ev.delta, active, cover)
	return m20fp_go(i+1, n, ev.x, active2, area2, sorted, cover)
}

func m20fp_sweepArea(maxY int, events []m20fp_event) int {
	sorted := make([]m20fp_event, len(events))
	copy(sorted, events)
	slices.SortStableFunc(sorted, func(a, b m20fp_event) int {
		if a.x < b.x {
			return -1
		}
		if a.x > b.x {
			return 1
		}
		return 0
	})
	cover := make([]int, maxY)
	return m20fp_go(0, len(sorted), 0, 0, 0, sorted, cover)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		events := make([]m20fp_event, 0, n*2)
		for i := 0; i < n; i++ {
			x1 := m20fp_mod(i*37+11, 420)
			y1 := m20fp_mod(i*53+7, 420)
			w := 10 + m20fp_mod(i*19+3, 70)
			h := 10 + m20fp_mod(i*23+5, 70)
			events = append(events,
				m20fp_event{x: x1, y1: y1, y2: y1 + h, delta: 1},
				m20fp_event{x: x1 + w, y1: y1, y2: y1 + h, delta: -1},
			)
		}
		return func(count int) int {
			m := count * 2
			if m > len(events) {
				m = len(events)
			}
			return m20fp_sweepArea(500, events[:m])
		}
	}
}
