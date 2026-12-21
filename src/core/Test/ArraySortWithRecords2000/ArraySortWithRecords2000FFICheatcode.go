// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArraySortWithRecords2000FFICheatcode

import (
	"slices"
	"strconv"
)

type aswrImp_item struct {
	id, score int
	tag       string
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		items := make([]aswrImp_item, size)
		for i := range items {
			items[i] = aswrImp_item{i, (i*97 + 31) % 503, "item_" + strconv.Itoa(i%17)}
		}
		return func(count int) int {
			out := make([]aswrImp_item, count)
			copy(out, items[:count])
			slices.SortStableFunc(out, func(a, b aswrImp_item) int { return a.score - b.score })
			acc := 0
			for i, r := range out {
				acc = (acc + (i+1)*(r.score+1) + r.id) % 1000003
			}
			return acc
		}
	}
}
