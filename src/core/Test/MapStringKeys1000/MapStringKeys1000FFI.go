// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_MapStringKeys1000FFI

import (
	"strconv"
)

type mskFFI_pair struct {
	k string
	v int
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		pa := make([]mskFFI_pair, 500)
		pb := make([]mskFFI_pair, 500)
		qs := make([]string, 1000)
		for i := 0; i < 500; i++ {
			pa[i] = mskFFI_pair{"key_" + strconv.Itoa((i*37)%500), i + 1}
			pb[i] = mskFFI_pair{"key_" + strconv.Itoa(250+(i*41)%500), i*2 + 3}
		}
		for i := 0; i < 1000; i++ {
			qs[i] = "key_" + strconv.Itoa((i*53)%800)
		}
		return func(_ int) int {
			ma := make(map[string]int, 500)
			for _, p := range pa {
				ma[p.k] += p.v
			}
			mb := make(map[string]int, 500)
			for _, p := range pb {
				mb[p.k] += p.v
			}
			merged := make(map[string]int, len(ma)+len(mb))
			for k, v := range ma {
				merged[k] = v
			}
			for k, v := range mb {
				merged[k] += v
			}
			filtered := make(map[string]int, len(merged))
			for k, v := range merged {
				if len(k) >= 5 && v%2 == 1 {
					filtered[k] = v
				}
			}
			hitSum := 0
			for _, k := range qs {
				hitSum += filtered[k]
			}
			foldSum := 0
			for k, v := range filtered {
				foldSum = (foldSum + len(k) + v) % 1000003
			}
			return (hitSum + foldSum) % 1000003
		}
	}
}
