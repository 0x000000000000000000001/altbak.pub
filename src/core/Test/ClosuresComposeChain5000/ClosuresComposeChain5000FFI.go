// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ClosuresComposeChain5000FFI

type cccFFI_stage struct{ a, b, c int }

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		stages := make([]cccFFI_stage, size)
		for i := range stages {
			stages[i] = cccFFI_stage{(i*7+3)%19 + 1, (i*13 + 5) % 97, (i*29 + 11) % 251}
		}
		return func(count int) int {
			pipeline := func(x int) int { return x }
			for i := 0; i < count; i++ {
				prev := pipeline
				cfg := stages[i]
				pipeline = func(x int) int {
					v := prev(x)
					return ((v*cfg.a + cfg.b) ^ cfg.c) & 1048575
				}
			}
			acc := 7
			for k := 10; k > 0; k-- {
				acc = (acc + pipeline(acc+k)) % 1000003
			}
			return acc
		}
	}
}
