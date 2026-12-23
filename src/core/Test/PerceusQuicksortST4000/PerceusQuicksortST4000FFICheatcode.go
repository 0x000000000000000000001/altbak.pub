// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusQuicksortST4000FFICheatcode

func m05imp_qsort(a []int, lo, hi int) {
	if lo >= hi {
		return
	}
	mid := (lo + hi) >> 1
	a[mid], a[hi] = a[hi], a[mid]
	pivot := a[hi]
	i := lo
	for j := lo; j < hi; j++ {
		if a[j] <= pivot {
			a[i], a[j] = a[j], a[i]
			i++
		}
	}
	a[i], a[hi] = a[hi], a[i]
	m05imp_qsort(a, lo, i-1)
	m05imp_qsort(a, i+1, hi)
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, size)
		seed := 12345
		for i := 0; i < size; i++ {
			seed = (seed*11035 + 12345) % 65521
			input[i] = seed
		}
		buf := make([]int, size)
		return func(count int) int {
			if count > len(buf) {
				buf = make([]int, count)
			}
			work := buf[:count]
			copy(work, input[:count])
			if count > 1 {
				m05imp_qsort(work, 0, count-1)
			}
			acc := 0
			for i := 0; i < count; i++ {
				acc = (acc*31 + work[i] + i) % 1000003
			}
			return acc
		}
	}
}
