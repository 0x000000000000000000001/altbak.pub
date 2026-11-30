// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TransformersStateExceptEval1000FFICheatcode

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		ops := make([]int, size)
		for i := range ops {
			ops[i] = (i*37 + 13) % 997
		}
		return func(count int) int {
			r0, r1, acc := 42, 43, 0
			for i := 0; i < count; i++ {
				op := ops[i]
				switch op % 5 {
				case 0:
					nr0 := (r0 + op*3 + 7) % 1000003
					acc = (acc + r0) % 1000003
					r0 = nr0
				case 1:
					nr1 := (r1 + r0 + 11) % 1000003
					acc = (acc + r1) % 1000003
					r1 = nr1
				case 2:
					r0 = (r0*3 + r1 + 1) % 1000003
				case 3:
					if op%15 == 3 {
						acc = (acc + 17) % 1000003
					} else {
						acc = (acc + op) % 1000003
					}
				default:
					acc = (acc + r0 + r1) % 1000003
					r0, r1 = r1, r0
				}
			}
			return (acc + r0*7 + r1*13) % 1000003
		}
	}
}
