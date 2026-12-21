// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArraySTSpliceSort5000FFICheatcode

import (
	"slices"
)

func asssImp_splice(a []int, start, del int, ins ...int) []int {
	n := len(a)
	if start < 0 {
		start += n
		if start < 0 {
			start = 0
		}
	} else if start > n {
		start = n
	}
	if del < 0 {
		del = 0
	} else if del > n-start {
		del = n - start
	}
	diff := len(ins) - del
	if diff > 0 {
		a = append(a, make([]int, diff)...)
	}
	copy(a[start+len(ins):], a[start+del:n])
	copy(a[start:], ins)
	return a[:n+diff]
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := range xs {
			xs[i] = (i*79 + 17) % 5000
		}
		return func(count int) int {
			st := make([]int, count, count+64)
			copy(st, xs[:count])
			for i := 0; i < 50; i++ {
				idx := i * 50
				st = asssImp_splice(st, idx, 2, idx+1, idx+2, idx+3)
			}
			st = asssImp_splice(st, -5, 2, 999, 998)
			st = asssImp_splice(st, 999999, 5, 777)
			for i := 0; i < 500; i++ {
				st[i*7] = (i*53 + 11) % 1000
			}
			st = append(st, 42)
			slices.Sort(st)
			acc := 0
			for _, x := range st {
				acc = (acc*3 + x) % 1000003
			}
			return acc
		}
	}
}
