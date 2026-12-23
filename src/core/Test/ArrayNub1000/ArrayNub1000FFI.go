// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayNub1000FFI

import (
	"sort"
)

func anFFI_nub(xs []int) []int {
	type pair struct{ idx, val int }
	indexed := make([]pair, len(xs))
	for i, v := range xs {
		indexed[i] = pair{i, v}
	}
	sort.Slice(indexed, func(i, j int) bool {
		if indexed[i].val != indexed[j].val {
			return indexed[i].val < indexed[j].val
		}
		return indexed[i].idx < indexed[j].idx
	})
	dedup := make([]pair, 0, len(indexed))
	for i, p := range indexed {
		if i == 0 || p.val != indexed[i-1].val {
			dedup = append(dedup, p)
		}
	}
	sort.Slice(dedup, func(i, j int) bool { return dedup[i].idx < dedup[j].idx })
	out := make([]int, len(dedup))
	for i, p := range dedup {
		out[i] = p.val
	}
	return out
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		input := make([]int, n)
		for i := 0; i < n; i++ {
			input[i] = (i*37 + 13) % 251
		}
		return func(count int) int {
			res := anFFI_nub(input[:count])
			total := 0
			for i, v := range res {
				total += (1 + i%2) * v
			}
			return total
		}
	}
}
