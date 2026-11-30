// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ClosuresComposeChain5000FFICheatcode

type cccImp_stage struct{ a, b, c int }

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		stages := make([]cccImp_stage, size)
		for i := range stages {
			stages[i] = cccImp_stage{(i*7+3)%19 + 1, (i*13 + 5) % 97, (i*29 + 11) % 251}
		}
		return func(count int) int {
			acc := 7
			for k := 10; k > 0; k-- {
				x := acc + k
				for i := 0; i < count; i++ {
					s := stages[i]
					x = ((x*s.a + s.b) ^ s.c) & 1048575
				}
				acc = (acc + x) % 1000003
			}
			return acc
		}
	}
}
