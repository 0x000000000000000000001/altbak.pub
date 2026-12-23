// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldStream2000FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(length int) int {
			acc := 0
			for r := 0; r < 40; r++ {
				sum := 0
				count := 0
				wIdx := 0
				wAcc := 0
				empty := true
				lo := 0
				hi := 0
				for k := 0; k < length; k++ {
					v := (k*13 + acc + 7) % 1009
					if v%3 == 0 || v%7 == 0 {
						continue
					}
					a := (v*5 + 11) % 10007
					sum = (sum + a) % 1000003
					count++
					wAcc = (wAcc + a*(wIdx%17+1)) % 1000003
					wIdx++
					if empty {
						empty = false
						lo = a
						hi = a
					} else {
						if a < lo {
							lo = a
						}
						if a > hi {
							hi = a
						}
					}
				}
				res := (sum + count*17 + wAcc*3 + (hi - lo)) % 1000003
				acc = (acc + res) % 1000003
			}
			return acc
		}
	}
}
