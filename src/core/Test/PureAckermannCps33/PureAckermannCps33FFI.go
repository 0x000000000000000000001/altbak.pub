// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PureAckermannCps33FFI

func pacFFI_ackCps(m, n int, k func(int) int) int {
	if m == 0 {
		return k(n + 1)
	}
	if n == 0 {
		return pacFFI_ackCps(m-1, 1, k)
	}
	return pacFFI_ackCps(m, n-1, func(v int) int {
		return pacFFI_ackCps(m-1, v, k)
	})
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			return pacFFI_ackCps(count, 3, func(x int) int { return x })
		}
	}
}
