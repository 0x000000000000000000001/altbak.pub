// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusNQueens9FFICheatcode

func m04imp_solve(n, row int, placed []int) int {
	if row == n {
		return 1
	}
	count := 0
	for q := 1; q <= n; q++ {
		ok := true
		for i := 0; i < row; i++ {
			d := row - i
			p := placed[i]
			if p == q || p == q+d || p == q-d {
				ok = false
				break
			}
		}
		if ok {
			placed[row] = q
			count += m04imp_solve(n, row+1, placed)
		}
	}
	return count
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(n int) int {
			var stackBuf [32]int
			placed := stackBuf[:]
			if n > len(stackBuf) {
				placed = make([]int, n)
			}
			return m04imp_solve(n, 0, placed)
		}
	}
}
