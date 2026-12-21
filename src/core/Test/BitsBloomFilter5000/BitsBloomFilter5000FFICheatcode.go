// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_BitsBloomFilter5000FFICheatcode

func m24imp_h1(x int32) uint32 {
	return uint32((x*26543+17)^int32(uint32(x)>>4)) & 16383
}

func m24imp_h2(x int32) uint32 {
	return uint32((x*15973+97)^int32(uint32(x)>>6)) & 16383
}

func m24imp_h3(x int32) uint32 {
	return uint32((x*31337+53)^int32(uint32(x)>>3)) & 16383
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			var words [1024]uint16
			n := int32(count)
			for i := int32(0); i < n; i++ {
				k := i * 2
				p1 := m24imp_h1(k)
				p2 := m24imp_h2(k)
				p3 := m24imp_h3(k)
				words[p1>>4] |= uint16(1) << (p1 & 15)
				words[p2>>4] |= uint16(1) << (p2 & 15)
				words[p3>>4] |= uint16(1) << (p3 & 15)
			}
			hits := 0
			limit := n * 2
			for i := int32(0); i < limit; i++ {
				p1 := m24imp_h1(i)
				if words[p1>>4]&(uint16(1)<<(p1&15)) == 0 {
					continue
				}
				p2 := m24imp_h2(i)
				if words[p2>>4]&(uint16(1)<<(p2&15)) == 0 {
					continue
				}
				p3 := m24imp_h3(i)
				if words[p3>>4]&(uint16(1)<<(p3&15)) != 0 {
					hits++
				}
			}
			return hits
		}
	}
}
