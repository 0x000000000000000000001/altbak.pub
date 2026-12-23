// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DpMatrixChain40FFICheatcode

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		dims := make([]int, n+1)
		for i := 0; i <= n; i++ {
			dims[i] = 5 + (i*17+11)%43
		}
		dp := make([]int, n*n)
		return func(count int) int {
			if len(dp) < count*count {
				dp = make([]int, count*count)
			}
			work := dp[:count*count]
			clear(work)
			for cl := 2; cl <= count; cl++ {
				maxI := count - cl
				for i := 0; i <= maxI; i++ {
					j := i + cl - 1
					best := 1000000000
					di := dims[i]
					dj1 := dims[j+1]
					rowI := i * count
					for k := i; k < j; k++ {
						cost := work[rowI+k] + work[(k+1)*count+j] + di*dims[k+1]*dj1
						if cost < best {
							best = cost
						}
					}
					work[rowI+j] = best
				}
			}
			return work[count-1] % 1000003
		}
	}
}
