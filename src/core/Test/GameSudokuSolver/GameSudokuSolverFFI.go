// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GameSudokuSolverFFI

func m15fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m15fp_peekOr(idx int, arr []int) int {
	if idx < 0 || idx >= len(arr) {
		return 0
	}
	return arr[idx]
}

func m15fp_boxOf(r, c int) int {
	return (r/3)*3 + (c / 3)
}

func m15fp_initLoop(idx int, board, rows, cols, boxes []int, empties []int) []int {
	if idx >= 81 {
		return empties
	}
	v := m15fp_peekOr(idx, board)
	if v == 0 {
		empties = append(empties, idx)
	} else {
		r := idx / 9
		c := m15fp_mod(idx, 9)
		b := m15fp_boxOf(r, c)
		bit := 1 << uint(v)
		rows[r] = m15fp_peekOr(r, rows) | bit
		cols[c] = m15fp_peekOr(c, cols) | bit
		boxes[b] = m15fp_peekOr(b, boxes) | bit
	}
	return m15fp_initLoop(idx+1, board, rows, cols, boxes, empties)
}

func m15fp_tryDigit(d, cell, r, c, b, used, pos, numEmpty int, board, rows, cols, boxes, empties []int) bool {
	if d > 9 {
		return false
	}
	bit := 1 << uint(d)
	if (used & bit) != 0 {
		return m15fp_tryDigit(d+1, cell, r, c, b, used, pos, numEmpty, board, rows, cols, boxes, empties)
	}
	rm := m15fp_peekOr(r, rows)
	cm := m15fp_peekOr(c, cols)
	bm := m15fp_peekOr(b, boxes)
	board[cell] = d
	rows[r] = rm | bit
	cols[c] = cm | bit
	boxes[b] = bm | bit
	if m15fp_backtrack(pos+1, numEmpty, board, rows, cols, boxes, empties) {
		return true
	}
	board[cell] = 0
	rows[r] = rm ^ (rm & bit)
	cols[c] = cm ^ (cm & bit)
	boxes[b] = bm ^ (bm & bit)
	return m15fp_tryDigit(d+1, cell, r, c, b, used, pos, numEmpty, board, rows, cols, boxes, empties)
}

func m15fp_backtrack(pos, numEmpty int, board, rows, cols, boxes, empties []int) bool {
	if pos >= numEmpty {
		return true
	}
	cell := m15fp_peekOr(pos, empties)
	r := cell / 9
	c := m15fp_mod(cell, 9)
	b := m15fp_boxOf(r, c)
	used := m15fp_peekOr(r, rows) | m15fp_peekOr(c, cols) | m15fp_peekOr(b, boxes)
	return m15fp_tryDigit(1, cell, r, c, b, used, pos, numEmpty, board, rows, cols, boxes, empties)
}

func m15fp_score(i, acc int, board []int) int {
	if i >= 81 {
		return acc
	}
	v := m15fp_peekOr(i, board)
	return m15fp_score(i+1, m15fp_mod(acc*11+v, 1000003), board)
}

func m15fp_solveSudoku(puzzle []int) int {
	board := make([]int, len(puzzle))
	copy(board, puzzle)
	rows := make([]int, 9)
	cols := make([]int, 9)
	boxes := make([]int, 9)
	empties := m15fp_initLoop(0, board, rows, cols, boxes, nil)
	m15fp_backtrack(0, len(empties), board, rows, cols, boxes, empties)
	return m15fp_score(0, 0, board)
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		puzzles := [][]int{
			{
				5, 3, 0, 0, 7, 0, 0, 0, 0,
				6, 0, 0, 1, 9, 5, 0, 0, 0,
				0, 9, 8, 0, 0, 0, 0, 6, 0,
				8, 0, 0, 0, 6, 0, 0, 0, 3,
				4, 0, 0, 8, 0, 3, 0, 0, 1,
				7, 0, 0, 0, 2, 0, 0, 0, 6,
				0, 6, 0, 0, 0, 0, 2, 8, 0,
				0, 0, 0, 4, 1, 9, 0, 0, 5,
				0, 0, 0, 0, 8, 0, 0, 7, 9,
			},
			{
				0, 0, 0, 2, 6, 0, 7, 0, 1,
				6, 8, 0, 0, 7, 0, 0, 9, 0,
				1, 9, 0, 0, 0, 4, 5, 0, 0,
				8, 2, 0, 1, 0, 0, 0, 4, 0,
				0, 0, 4, 6, 0, 2, 9, 0, 0,
				0, 5, 0, 0, 0, 3, 0, 2, 8,
				0, 0, 9, 3, 0, 0, 0, 7, 4,
				0, 4, 0, 0, 5, 0, 0, 3, 6,
				7, 0, 3, 0, 1, 8, 0, 0, 0,
			},
			{
				0, 2, 0, 6, 0, 8, 0, 0, 0,
				5, 8, 0, 0, 0, 9, 7, 0, 0,
				0, 0, 0, 0, 4, 0, 0, 0, 0,
				3, 7, 0, 0, 0, 0, 5, 0, 0,
				6, 0, 0, 0, 0, 0, 0, 0, 4,
				0, 0, 8, 0, 0, 0, 0, 1, 3,
				0, 0, 0, 0, 2, 0, 0, 0, 0,
				0, 0, 9, 8, 0, 0, 0, 3, 6,
				0, 0, 0, 3, 0, 6, 0, 9, 0,
			},
		}
		return func(count int) int {
			if count > len(puzzles) {
				count = len(puzzles)
			}
			acc := 0
			for i := 0; i < count; i++ {
				acc = m15fp_mod(acc*31+m15fp_solveSudoku(puzzles[i]), 1000003)
			}
			return acc
		}
	}
}
