package Test_MapUnionWithAsymmetric2000FFICheatcode

import "strconv"

type muwaImp_entry struct {
	k string
	v int
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		deltas := make([][]muwaImp_entry, size)
		for i := 0; i < size; i++ {
			k1 := "sym_" + strconv.Itoa((i*11+3)%503)
			v1 := (i % 17) + 1
			k2 := "sym_" + strconv.Itoa((i*7+1)%503)
			v2 := (i % 13) + 1
			if k1 == k2 {
				deltas[i] = []muwaImp_entry{{k2, v2}}
			} else {
				deltas[i] = []muwaImp_entry{{k1, v1}, {k2, v2}}
			}
		}
		return func(count int) int {
			merged := make(map[string]int, 512)
			for i := 0; i < count; i++ {
				for _, e := range deltas[i] {
					merged[e.k] += e.v
				}
			}
			total := 0
			for _, v := range merged {
				total = (total + v) % 1000000007
			}
			return total + len(merged)
		}
	}
}
