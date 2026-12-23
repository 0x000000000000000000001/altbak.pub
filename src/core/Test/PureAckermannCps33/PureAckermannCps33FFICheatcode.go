// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PureAckermannCps33FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			var buf [128]int
			stack := buf[:1]
			stack[0] = count
			n := 3
			for len(stack) > 0 {
				m := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if m == 0 {
					n++
				} else if n == 0 {
					stack = append(stack, m-1)
					n = 1
				} else {
					stack = append(stack, m-1, m)
					n--
				}
			}
			return n
		}
	}
}
