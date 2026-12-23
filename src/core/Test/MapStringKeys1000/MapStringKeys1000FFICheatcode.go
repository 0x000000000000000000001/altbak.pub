// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_MapStringKeys1000FFICheatcode

import (
	"strconv"
)

type mskImp_pair struct {
	k string
	v int
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		pa := make([]mskImp_pair, 500)
		pb := make([]mskImp_pair, 500)
		qs := make([]string, 1000)
		for i := 0; i < 500; i++ {
			pa[i] = mskImp_pair{"key_" + strconv.Itoa((i*37)%500), i + 1}
			pb[i] = mskImp_pair{"key_" + strconv.Itoa(250+(i*41)%500), i*2 + 3}
		}
		for i := 0; i < 1000; i++ {
			qs[i] = "key_" + strconv.Itoa((i*53)%800)
		}
		return func(_ int) int {
			m := make(map[string]int, 768)
			for _, p := range pa {
				m[p.k] += p.v
			}
			for _, p := range pb {
				m[p.k] += p.v
			}
			foldSum := 0
			for k, v := range m {
				if len(k) >= 5 && v&1 == 1 {
					foldSum = (foldSum + len(k) + v) % 1000003
				} else {
					delete(m, k)
				}
			}
			hitSum := 0
			for _, k := range qs {
				hitSum += m[k]
			}
			return (hitSum + foldSum) % 1000003
		}
	}
}
