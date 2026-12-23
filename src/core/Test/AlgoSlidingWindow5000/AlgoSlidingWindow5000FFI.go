// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AlgoSlidingWindow5000FFI

type m25fp_swState struct {
	i, hd, tl, acc int
}

type m25fp_lrState struct {
	i, sp, best int
}

type m25fp_popRes struct {
	sp, best int
}

func m25fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m25fp_runST(f func() int) int { return f() }

func m25fp_peekOr(idx int, arr []int) int {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0
}

func m25fp_poke(idx, val int, arr []int) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m25fp_popBack(xs []int, hd, tl, v int, deq []int) int {
	if tl <= hd {
		return tl
	}
	idx := m25fp_peekOr(tl-1, deq)
	if m25fp_peekOr(idx, xs) <= v {
		return m25fp_popBack(xs, hd, tl-1, v, deq)
	}
	return tl
}

func m25fp_swStep(k, n int, xs, deq []int, st m25fp_swState) (m25fp_swState, int, bool) {
	if st.i >= n {
		return st, st.acc, true
	}
	v := m25fp_peekOr(st.i, xs)
	hd1 := st.hd
	if st.hd < st.tl {
		front := m25fp_peekOr(st.hd, deq)
		if front <= st.i-k {
			hd1 = st.hd + 1
		}
	}
	tl1 := m25fp_popBack(xs, hd1, st.tl, v, deq)
	m25fp_poke(tl1, st.i, deq)
	tl2 := tl1 + 1
	acc := st.acc
	if st.i >= k-1 {
		bestIdx := m25fp_peekOr(hd1, deq)
		acc = m25fp_mod(acc+m25fp_peekOr(bestIdx, xs), 1000003)
	}
	return m25fp_swState{i: st.i + 1, hd: hd1, tl: tl2, acc: acc}, 0, false
}

func m25fp_slidingWindowMax(k int, xs []int) int {
	return m25fp_runST(func() int {
		n := len(xs)
		deq := make([]int, n)
		st := m25fp_swState{i: 0, hd: 0, tl: 0, acc: 0}
		for {
			next, doneVal, done := m25fp_swStep(k, n, xs, deq, st)
			if done {
				return doneVal
			}
			st = next
		}
	})
}

func m25fp_popLoop(heights []int, i, h, sp, best int, stk []int) m25fp_popRes {
	if sp <= 0 {
		return m25fp_popRes{sp: sp, best: best}
	}
	topIdx := m25fp_peekOr(sp-1, stk)
	topH := m25fp_peekOr(topIdx, heights)
	if topH > h {
		sp1 := sp - 1
		var width int
		if sp1 == 0 {
			width = i
		} else {
			prevIdx := m25fp_peekOr(sp1-1, stk)
			width = i - prevIdx - 1
		}
		area := topH * width
		if area > best {
			best = area
		}
		return m25fp_popLoop(heights, i, h, sp1, best, stk)
	}
	return m25fp_popRes{sp: sp, best: best}
}

func m25fp_lrStep(n int, heights, stk []int, st m25fp_lrState) (m25fp_lrState, int, bool) {
	if st.i > n {
		return st, st.best, true
	}
	h := 0
	if st.i < n {
		h = m25fp_peekOr(st.i, heights)
	}
	res := m25fp_popLoop(heights, st.i, h, st.sp, st.best, stk)
	m25fp_poke(res.sp, st.i, stk)
	return m25fp_lrState{i: st.i + 1, sp: res.sp + 1, best: res.best}, 0, false
}

func m25fp_largestRect(heights []int) int {
	return m25fp_runST(func() int {
		n := len(heights)
		stk := make([]int, n+1)
		st := m25fp_lrState{i: 0, sp: 0, best: 0}
		for {
			next, doneVal, done := m25fp_lrStep(n, heights, stk, st)
			if done {
				return doneVal
			}
			st = next
		}
	})
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, n)
		for i := 0; i < n; i++ {
			xs[i] = 1 + m25fp_mod(i*73+19, 1000)
		}
		return func(count int) int {
			arr := xs[:count]
			s1 := m25fp_slidingWindowMax(64, arr)
			s2 := m25fp_largestRect(arr)
			return m25fp_mod(s1+s2, 1000003)
		}
	}
}
