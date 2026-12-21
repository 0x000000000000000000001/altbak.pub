// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_IntBitsHash10000FFICheatcode

import (
	"math"
)

func ibhImp_jsMul(a, b int32) int32 {
	p := float64(a) * float64(b)
	bits := math.Float64bits(p)
	exp := int((bits>>52)&0x7ff) - 1023
	if exp < 0 {
		return 0
	}
	mant := (bits & ((1 << 52) - 1)) | (1 << 52)
	var u uint32
	if exp <= 52 {
		u = uint32(mant >> uint(52-exp))
	} else if exp < 84 {
		u = uint32(mant << uint(exp-52))
	}
	if bits>>63 != 0 {
		return -int32(u)
	}
	return int32(u)
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int32, size)
		for i := 0; i < size; i++ {
			xs[i] = ibhImp_jsMul(int32(i), -1640531535) ^ int32(i*31+17)
		}
		return func(count int) int {
			h := int32(-2128831035)
			for i := 0; i < count; i++ {
				h1 := ibhImp_jsMul(h^xs[i], 16777619)
				h2 := (h1 << 13) | int32(uint32(h1)>>19)
				h = (ibhImp_jsMul(h2, 5) + 386429219) ^ int32(uint32(h2)>>16)
			}
			return int(h & 2147483647)
		}
	}
}
