// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PureMutualRec1000FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			total := 0
			for r := 10; r > 0; r-- {
				acc := r
				state := 0
				for n := count; n > 0; n-- {
					switch state {
					case 0:
						acc = (acc + n) % 1000003
						state = 1
					case 1:
						acc = (acc + n*2 + 1) % 1000003
						state = 2
					default:
						acc = (acc + (n % 17) + 3) % 1000003
						state = 0
					}
				}
				total += acc
			}
			return total
		}
	}
}
