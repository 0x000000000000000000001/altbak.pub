package Test_ListSortGuardStruct1000FFICheatcode

import "strconv"

type lsgsImp_item struct {
	id     int
	name   string
	weight int
	tag    int
	deps   []int
}

type lsgsImp_frame struct {
	isItem bool
	item   lsgsImp_item
	key    int
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		items := make([]lsgsImp_item, size)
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
			items[i] = lsgsImp_item{
				id:     i,
				name:   "mod_" + strconv.Itoa(i),
				weight: (i*17 + 3) % 97,
				tag:    i % 7,
				deps:   deps,
			}
		}
		return func(count int) int {
			visited := make([]bool, count)
			stk := make([]lsgsImp_frame, 0, count*2)
			for i := count - 1; i >= 0; i-- {
				stk = append(stk, lsgsImp_frame{key: i})
			}
			acc := 0
			for len(stk) > 0 {
				top := stk[len(stk)-1]
				stk = stk[:len(stk)-1]
				if top.isItem {
					it := top.item
					acc = (acc*31 + it.id*7 + it.weight + it.tag) % 1000003
				} else if top.key >= 0 && top.key < count && !visited[top.key] {
					visited[top.key] = true
					it := items[top.key]
					stk = append(stk, lsgsImp_frame{isItem: true, item: it})
					for j := len(it.deps) - 1; j >= 0; j-- {
						stk = append(stk, lsgsImp_frame{key: it.deps[j]})
					}
				}
			}
			return acc
		}
	}
}
