// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_SimGameOfLife32FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		var initGrid [1024]uint8
		for i := 0; i < 1024; i++ {
			if (i*17+3)%5 < 2 {
				initGrid[i] = 1
			}
		}
		return func(gens int) int {
			var a, b [1024]uint8
			a = initGrid
			cur, nxt := a[:], b[:]
			for g := 0; g < gens; g++ {
				for y := 0; y < 32; y++ {
					ym := ((y - 1) & 31) * 32
					y0 := y * 32
					yp := ((y + 1) & 31) * 32
					for x := 0; x < 32; x++ {
						xm := (x - 1) & 31
						xp := (x + 1) & 31
						nb := cur[ym+xm] + cur[ym+x] + cur[ym+xp] +
							cur[y0+xm] + cur[y0+xp] +
							cur[yp+xm] + cur[yp+x] + cur[yp+xp]
						if nb == 3 || (cur[y0+x] == 1 && nb == 2) {
							nxt[y0+x] = 1
						} else {
							nxt[y0+x] = 0
						}
					}
				}
				cur, nxt = nxt, cur
			}
			acc := 0
			for i := 0; i < 1024; i++ {
				acc = (acc + int(cur[i])*(i+1)) % 1000003
			}
			return acc
		}
	}
}
