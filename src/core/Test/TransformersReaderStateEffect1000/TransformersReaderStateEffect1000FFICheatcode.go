// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TransformersReaderStateEffect1000FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			st, ref := 1, 7
			const mul, bias, mask = 1103515245, 12345, 1048575
			for i := 0; i < count; i++ {
				st = (int(int32(st)*int32(mul)) + bias + i) & mask
				if i&3 == 0 {
					ref = (ref + st) & mask
				}
			}
			return (st + ref) & mask
		}
	}
}
