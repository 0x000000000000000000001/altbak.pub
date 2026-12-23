package Test_ListSortGuardStruct1000FFI

import "strconv"

type lsgsFFI_item struct {
	id     int
	name   string
	weight int
	tag    int
	deps   []int
}

type lsgsFFI_frame struct {
	isItem bool
	item   lsgsFFI_item
	key    int
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		items := make([]lsgsFFI_item, size)
		for i := 0; i < size; i++ {
			var deps []int
			switch {
			case i == 0:
			case i == 1:
				deps = []int{0}
			case i < 5:
				deps = []int{i - 1, i - 2}
			default:
				deps = []int{i - 1, i - 2, (i * 7) % i, (i*13 + 1) % i}
			}
			items[i] = lsgsFFI_item{
				id:     i,
				name:   "mod_" + strconv.Itoa(i),
				weight: (i*17 + 3) % 97,
				tag:    i % 7,
				deps:   deps,
			}
		}
		return func(count int) int {
			visited := make([]bool, count)
			stk := make([]lsgsFFI_frame, 0, count*2)
			for i := count - 1; i >= 0; i-- {
				stk = append(stk, lsgsFFI_frame{key: i})
			}
			sorted := make([]lsgsFFI_item, 0, count)
			for len(stk) > 0 {
				top := stk[len(stk)-1]
				stk = stk[:len(stk)-1]
				if top.isItem {
					sorted = append(sorted, top.item)
				} else if top.key >= 0 && top.key < count && !visited[top.key] {
					visited[top.key] = true
					it := items[top.key]
					stk = append(stk, lsgsFFI_frame{isItem: true, item: it})
					for j := len(it.deps) - 1; j >= 0; j-- {
						stk = append(stk, lsgsFFI_frame{key: it.deps[j]})
					}
				}
			}
			acc := 0
			for _, it := range sorted {
				acc = (acc*31 + it.id*7 + it.weight + it.tag) % 1000003
			}
			return acc
		}
	}
}
