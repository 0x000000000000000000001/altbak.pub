// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TailRecMEither10000FFI

type trmeFFI_state struct{ i, a, b int }

func trmeFFI_step(n int, st trmeFFI_state) (trmeFFI_state, int, bool, bool) {
	if st.i >= n {
		return st, (st.a*7 + st.b*13) % 1000003, true, true
	}
	if st.a < 0 {
		return st, -1, true, false
	}
	return trmeFFI_state{st.i + 1, (st.a + st.b + st.i) % 1000003, (st.b*3 + st.a + 1) % 1000003}, 0, false, true
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			st := trmeFFI_state{0, 1, 2}
			for {
				nxt, val, done, ok := trmeFFI_step(count, st)
				if !ok {
					return -1
				}
				if done {
					return val
				}
				st = nxt
			}
		}
	}
}
