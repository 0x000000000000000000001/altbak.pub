// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DpMatrixChain40FFI

func m12fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m12fp_peekOr(idx int, arr []int) int {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return arr[idx]
}

func m12fp_dimAt(dims []int, k int) int {
	if k < 0 || k >= len(dims) {
		return 1
	}
	return dims[k]
}

func m12fp_kLoop(i, j, k, best, n int, dims, dp []int) int {
	if k >= j {
		return best
	}
	leftCost := m12fp_peekOr(i*n+k, dp)
	rightCost := m12fp_peekOr((k+1)*n+j, dp)
	cost := leftCost + rightCost + m12fp_dimAt(dims, i)*m12fp_dimAt(dims, k+1)*m12fp_dimAt(dims, j+1)
	if cost < best {
		best = cost
	}
	return m12fp_kLoop(i, j, k+1, best, n, dims, dp)
}

func m12fp_iLoop(i, maxI, chainLen, n int, dims, dp []int) {
	if i > maxI {
		return
	}
	j := i + chainLen - 1
	best := m12fp_kLoop(i, j, i, 1000000000, n, dims, dp)
	dp[i*n+j] = best
	m12fp_iLoop(i+1, maxI, chainLen, n, dims, dp)
}

func m12fp_lenLoop(chainLen, n int, dims, dp []int) {
	if chainLen > n {
		return
	}
	m12fp_iLoop(0, n-chainLen, chainLen, n, dims, dp)
	m12fp_lenLoop(chainLen+1, n, dims, dp)
}

func m12fp_matrixChain(dims []int) int {
	n := len(dims) - 1
	dp := make([]int, n*n)
	m12fp_lenLoop(2, n, dims, dp)
	return m12fp_peekOr(n-1, dp)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		dims := make([]int, n+1)
		for i := 0; i <= n; i++ {
			dims[i] = 5 + m12fp_mod(i*17+11, 43)
		}
		return func(count int) int {
			return m12fp_mod(m12fp_matrixChain(dims[:count+1]), 1000003)
		}
	}
}
