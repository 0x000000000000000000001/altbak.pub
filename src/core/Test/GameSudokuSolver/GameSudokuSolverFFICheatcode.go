// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_GameSudokuSolverFFICheatcode

func m15imp_bt(pos, nemp int, bd *[81]int32, rows, cols, boxes *[9]uint16, emp *[81]int) bool {
	if pos >= nemp {
		return true
	}
	cell := emp[pos]
	r := cell / 9
	c := cell % 9
	b := (r/3)*3 + (c / 3)
	used := rows[r] | cols[c] | boxes[b]
	for d := 1; d <= 9; d++ {
		bit := uint16(1) << uint(d)
		if (used & bit) != 0 {
			continue
		}
		bd[cell] = int32(d)
		rows[r] |= bit
		cols[c] |= bit
		boxes[b] |= bit
		if m15imp_bt(pos+1, nemp, bd, rows, cols, boxes, emp) {
			return true
		}
		bd[cell] = 0
		rows[r] &^= bit
		cols[c] &^= bit
		boxes[b] &^= bit
	}
	return false
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		puzzles := [3][81]int32{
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
			for p := 0; p < count; p++ {
				bd := puzzles[p]
				var rows, cols, boxes [9]uint16
				var emp [81]int
				nemp := 0
				for i := 0; i < 81; i++ {
					v := bd[i]
					if v == 0 {
						emp[nemp] = i
						nemp++
					} else {
						r := i / 9
						c := i % 9
						b := (r/3)*3 + (c / 3)
						bit := uint16(1) << uint(v)
						rows[r] |= bit
						cols[c] |= bit
						boxes[b] |= bit
					}
				}
				m15imp_bt(0, nemp, &bd, &rows, &cols, &boxes, &emp)
				sc := 0
				for i := 0; i < 81; i++ {
					sc = (sc*11 + int(bd[i])) % 1000003
				}
				acc = (acc*31 + sc) % 1000003
			}
			return acc
		}
	}
}
