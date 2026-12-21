// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_SimGameOfLife32FFI

func m14fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m14fp_peekOr(idx int, arr []int) int {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return arr[idx]
}

func m14fp_colLoop(x, size, mask, rowUp, rowMid, rowDn int, cur, nxt []int) {
	if x >= size {
		return
	}
	xm := x - 1
	if x == 0 {
		xm = mask
	}
	xp := x + 1
	if x == mask {
		xp = 0
	}
	nb := m14fp_peekOr(rowUp+xm, cur) +
		m14fp_peekOr(rowUp+x, cur) +
		m14fp_peekOr(rowUp+xp, cur) +
		m14fp_peekOr(rowMid+xm, cur) +
		m14fp_peekOr(rowMid+xp, cur) +
		m14fp_peekOr(rowDn+xm, cur) +
		m14fp_peekOr(rowDn+x, cur) +
		m14fp_peekOr(rowDn+xp, cur)
	self := m14fp_peekOr(rowMid+x, cur)
	if nb == 3 || (self == 1 && nb == 2) {
		nxt[rowMid+x] = 1
	} else {
		nxt[rowMid+x] = 0
	}
	m14fp_colLoop(x+1, size, mask, rowUp, rowMid, rowDn, cur, nxt)
}

func m14fp_rowLoop(y, size, mask int, cur, nxt []int) {
	if y >= size {
		return
	}
	ym := y - 1
	if y == 0 {
		ym = mask
	}
	yp := y + 1
	if y == mask {
		yp = 0
	}
	m14fp_colLoop(0, size, mask, ym*size, y*size, yp*size, cur, nxt)
	m14fp_rowLoop(y+1, size, mask, cur, nxt)
}

func m14fp_sumGrid(i, total, acc int, cur []int) int {
	if i >= total {
		return acc
	}
	v := m14fp_peekOr(i, cur)
	return m14fp_sumGrid(i+1, total, m14fp_mod(acc+v*(i+1), 1000003), cur)
}

func m14fp_genLoop(g, maxG, size int, cur, nxt []int) int {
	if g >= maxG {
		return m14fp_sumGrid(0, size*size, 0, cur)
	}
	m14fp_rowLoop(0, size, size-1, cur, nxt)
	return m14fp_genLoop(g+1, maxG, size, nxt, cur)
}

func m14fp_simulate(size, gens int, initial []int) int {
	a := make([]int, len(initial))
	copy(a, initial)
	b := make([]int, size*size)
	return m14fp_genLoop(0, gens, size, a, b)
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		const size = 32
		initGrid := make([]int, size*size)
		for i := 0; i < size*size; i++ {
			if m14fp_mod(i*17+3, 5) < 2 {
				initGrid[i] = 1
			}
		}
		return func(gens int) int {
			return m14fp_simulate(size, gens, initGrid)
		}
	}
}
