// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_MapCompositeKey1000FFICheatcode

import (
	"strconv"
)

type mckImp_key struct {
	a int
	b string
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		ks := make([]mckImp_key, size)
		for i := range ks {
			ks[i] = mckImp_key{(i * 19) % 97, "tag_" + strconv.Itoa(i%29)}
		}
		return func(count int) int {
			m := make(map[mckImp_key]int, 1024)
			for i := 0; i < count; i++ {
				m[ks[i]]++
			}
			delN := 200
			if count < delN {
				delN = count
			}
			for i := 0; i < delN; i++ {
				if m[ks[i]]%3 == 0 {
					delete(m, ks[i])
				}
			}
			hitSum := 0
			for i := 0; i < count; i++ {
				hitSum += m[ks[i]]
			}
			foldSum := 0
			for k, v := range m {
				foldSum = (foldSum + k.a*7 + v) % 1000003
			}
			return (hitSum + foldSum) % 1000003
		}
	}
}
