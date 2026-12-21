// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PurePatternMatch10000FFICheatcode

type ppmCC_Op struct {
	tag uint8
	a, b, c int32
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ops := make([]ppmCC_Op, n)
		for i := 0; i < n; i++ {
			switch i % 6 {
			case 0:
				ops[i] = ppmCC_Op{0, int32(i % 97), 0, 0}
			case 1:
				ops[i] = ppmCC_Op{1, int32(i % 53), 0, 0}
			case 2:
				ops[i] = ppmCC_Op{2, int32(i % 41), int32(i % 29), 0}
			case 3:
				ops[i] = ppmCC_Op{3, int32(i % 83), int32(i % 19), 0}
			case 4:
				ops[i] = ppmCC_Op{4, int32(i % 17), int32((i % 13) + 1), 0}
			default:
				ops[i] = ppmCC_Op{5, int32(i % 3), int32(i % 61), int32(i % 37)}
			}
		}
		return func(count int) int {
			acc := int32(0)
			for i := 0; i < count; i++ {
				op := ops[i]
				switch op.tag {
				case 0:
					acc += op.a
				case 1:
					acc -= op.a
				case 2:
					acc += op.a + op.b
				case 3:
					acc += op.a - op.b
				case 4:
					acc += op.a * op.b
				default:
					if op.a == 0 {
						acc += op.b
					} else {
						acc += op.c
					}
				}
			}
			return int(acc)
		}
	}
}
