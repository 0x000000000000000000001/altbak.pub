// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_NumImageBlur32FFICheatcode

func MakeAction(sz int) func() func(int) int {
	return func() func(int) int {
		total := sz * sz
		src := make([]int32, total)
		for i := 0; i < total; i++ {
			src[i] = int32((i*53 + 17) % 256)
		}
		blur := make([]int32, total)
		return func(count int) int {
			ct := count * count
			if ct > len(blur) {
				blur = make([]int32, ct)
			}
			clear(blur[:ct])
			for y := 1; y < count-1; y++ {
				r0 := (y - 1) * count
				r1 := y * count
				r2 := (y + 1) * count
				for x := 1; x < count-1; x++ {
					blur[r1+x] = (src[r0+x-1] + src[r0+x]*2 + src[r0+x+1] +
						src[r1+x-1]*2 + src[r1+x]*4 + src[r1+x+1]*2 +
						src[r2+x-1] + src[r2+x]*2 + src[r2+x+1]) / 16
				}
			}
			acc := int64(0)
			for y := 1; y < count-1; y++ {
				r0 := (y - 1) * count
				r1 := y * count
				r2 := (y + 1) * count
				for x := 1; x < count-1; x++ {
					gx := (blur[r0+x+1] + blur[r1+x+1]*2 + blur[r2+x+1]) -
						(blur[r0+x-1] + blur[r1+x-1]*2 + blur[r2+x-1])
					gy := (blur[r2+x-1] + blur[r2+x]*2 + blur[r2+x+1]) -
						(blur[r0+x-1] + blur[r0+x]*2 + blur[r0+x+1])
					if gx < 0 {
						gx = -gx
					}
					if gy < 0 {
						gy = -gy
					}
					acc = (acc*3 + int64(gx+gy)) % 1000003
				}
			}
			return int(acc)
		}
	}
}
