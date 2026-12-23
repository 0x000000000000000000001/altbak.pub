// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusQuicksortST4000FFI

type m05fp_partState struct {
	i int
	j int
}

type m05fp_step[S, R any] struct {
	done bool
	next S
	res  R
}

func m05fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m05fp_tailRec[S, R any](f func(S) m05fp_step[S, R], init S) R {
	s := init
	for {
		st := f(s)
		if st.done {
			return st.res
		}
		s = st.next
	}
}

func m05fp_peekOr(idx int, arr []int) int {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0
}

func m05fp_poke(idx, val int, arr []int) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m05fp_swapAt(i, j int, arr []int) {
	vi := m05fp_peekOr(i, arr)
	vj := m05fp_peekOr(j, arr)
	m05fp_poke(i, vj, arr)
	m05fp_poke(j, vi, arr)
}

func m05fp_partition(arr []int, lo, hi int) int {
	mid := (lo + hi) / 2
	m05fp_swapAt(mid, hi, arr)
	pivot := m05fp_peekOr(hi, arr)
	return m05fp_tailRec(func(st m05fp_partState) m05fp_step[m05fp_partState, int] {
		if st.j >= hi {
			m05fp_swapAt(st.i, hi, arr)
			return m05fp_step[m05fp_partState, int]{done: true, res: st.i}
		}
		vj := m05fp_peekOr(st.j, arr)
		if vj <= pivot {
			m05fp_swapAt(st.i, st.j, arr)
			return m05fp_step[m05fp_partState, int]{next: m05fp_partState{i: st.i + 1, j: st.j + 1}}
		}
		return m05fp_step[m05fp_partState, int]{next: m05fp_partState{i: st.i, j: st.j + 1}}
	}, m05fp_partState{i: lo, j: lo})
}

func m05fp_qsort(arr []int, lo, hi int) {
	if lo >= hi {
		return
	}
	p := m05fp_partition(arr, lo, hi)
	m05fp_qsort(arr, lo, p-1)
	m05fp_qsort(arr, p+1, hi)
}

func m05fp_checksumGo(xs []int, i, n, acc int) int {
	if i >= n {
		return acc
	}
	v := m05fp_peekOr(i, xs)
	return m05fp_checksumGo(xs, i+1, n, m05fp_mod(acc*31+v+i, 1000003))
}

func m05fp_buildInput(n int) []int {
	arr := make([]int, 0, n)
	type m05fp_fillState struct {
		i    int
		seed int
	}
	m05fp_tailRec(func(st m05fp_fillState) m05fp_step[m05fp_fillState, struct{}] {
		if st.i >= n {
			return m05fp_step[m05fp_fillState, struct{}]{done: true}
		}
		next := m05fp_mod(st.seed*11035+12345, 65521)
		arr = append(arr, next)
		return m05fp_step[m05fp_fillState, struct{}]{next: m05fp_fillState{i: st.i + 1, seed: next}}
	}, m05fp_fillState{i: 0, seed: 12345})
	return arr
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		input := m05fp_buildInput(size)
		return func(count int) int {
			arr := make([]int, count)
			copy(arr, input[:count])
			if count > 1 {
				m05fp_qsort(arr, 0, count-1)
			}
			return m05fp_checksumGo(arr, 0, len(arr), 0)
		}
	}
}
