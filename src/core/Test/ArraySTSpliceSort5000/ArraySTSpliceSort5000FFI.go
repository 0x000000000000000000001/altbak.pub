// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArraySTSpliceSort5000FFI

import (
	"slices"
)

func asssFFI_splice(a []int, start, del int, ins ...int) []int {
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
	out := make([]int, 0, n-del+len(ins))
	out = append(out, a[:start]...)
	out = append(out, ins...)
	out = append(out, a[start+del:]...)
	return out
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, size)
		for i := range xs {
			xs[i] = (i*79 + 17) % 5000
		}
		return func(count int) int {
			st := make([]int, count)
			copy(st, xs[:count])
			for i := 0; i < 50; i++ {
				idx := i * 50
				st = asssFFI_splice(st, idx, 2, idx+1, idx+2, idx+3)
			}
			st = asssFFI_splice(st, -5, 2, 999, 998)
			st = asssFFI_splice(st, 999999, 5, 777)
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
