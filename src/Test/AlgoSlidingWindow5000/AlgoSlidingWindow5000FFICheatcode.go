// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AlgoSlidingWindow5000FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int32, n)
		for i := 0; i < n; i++ {
			xs[i] = int32(1 + (i*73+19)%1000)
		}
		deq := make([]int, n)
		stk := make([]int, n+1)
		return func(count int) int {
			if count > len(deq) {
				deq = make([]int, count)
				stk = make([]int, count+1)
			}
			const k = 64
			hd, tl := 0, 0
			s1 := int32(0)
			for i := 0; i < count; i++ {
				v := xs[i]
				if hd < tl && deq[hd] <= i-k {
					hd++
				}
				for tl > hd && xs[deq[tl-1]] <= v {
					tl--
				}
				deq[tl] = i
				tl++
				if i >= k-1 {
					s1 = (s1 + xs[deq[hd]]) % 1000003
				}
			}
			sp := 0
			best := int32(0)
			for i := 0; i <= count; i++ {
				h := int32(0)
				if i < count {
					h = xs[i]
				}
				for sp > 0 && xs[stk[sp-1]] > h {
					sp--
					th := xs[stk[sp]]
					width := i
					if sp > 0 {
						width = i - stk[sp-1] - 1
					}
					area := th * int32(width)
					if area > best {
						best = area
					}
				}
				stk[sp] = i
				sp++
			}
			return int((s1 + best) % 1000003)
		}
	}
}
