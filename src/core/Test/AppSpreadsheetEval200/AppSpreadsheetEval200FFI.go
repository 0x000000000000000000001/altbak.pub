// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppSpreadsheetEval200FFI

type m40fp_Formula interface{ m40fp_isFormula() }
type m40fp_FConst struct{ v int }
type m40fp_FRef struct{ idx int }
type m40fp_FAdd struct{ a, b m40fp_Formula }
type m40fp_FMul struct{ a, b m40fp_Formula }
type m40fp_FSumRange struct{ lo, hi int }
type m40fp_FIfPos struct{ c, t, e m40fp_Formula }

func (*m40fp_FConst) m40fp_isFormula()    {}
func (*m40fp_FRef) m40fp_isFormula()      {}
func (*m40fp_FAdd) m40fp_isFormula()      {}
func (*m40fp_FMul) m40fp_isFormula()      {}
func (*m40fp_FSumRange) m40fp_isFormula() {}
func (*m40fp_FIfPos) m40fp_isFormula()    {}

func m40fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m40fp_evalCell(sheet []m40fp_Formula, idx int, vals []int, done []bool) int {
	if idx < 0 || idx >= len(sheet) {
		return 0
	}
	if done[idx] {
		return vals[idx]
	}
	v := m40fp_evalFormula(sheet, sheet[idx], vals, done)
	vals[idx] = v
	done[idx] = true
	return v
}

func m40fp_evalFormula(sheet []m40fp_Formula, f m40fp_Formula, vals []int, done []bool) int {
	switch x := f.(type) {
	case *m40fp_FConst:
		return x.v
	case *m40fp_FRef:
		return m40fp_evalCell(sheet, x.idx, vals, done)
	case *m40fp_FAdd:
		va := m40fp_evalFormula(sheet, x.a, vals, done)
		vb := m40fp_evalFormula(sheet, x.b, vals, done)
		return m40fp_mod(va+vb, 1000003)
	case *m40fp_FMul:
		va := m40fp_evalFormula(sheet, x.a, vals, done)
		vb := m40fp_evalFormula(sheet, x.b, vals, done)
		return m40fp_mod(va*vb, 1000003)
	case *m40fp_FSumRange:
		acc := 0
		for i := x.lo; i <= x.hi; i++ {
			acc = m40fp_mod(acc+m40fp_evalCell(sheet, i, vals, done), 1000003)
		}
		return acc
	case *m40fp_FIfPos:
		vc := m40fp_evalFormula(sheet, x.c, vals, done)
		if m40fp_mod(vc, 2) == 0 {
			return m40fp_evalFormula(sheet, x.t, vals, done)
		}
		return m40fp_evalFormula(sheet, x.e, vals, done)
	}
	return 0
}

func m40fp_evalSheet(sheet []m40fp_Formula) int {
	n := len(sheet)
	vals := make([]int, n)
	done := make([]bool, n)
	acc := 0
	for i := 0; i < n; i++ {
		v := m40fp_evalCell(sheet, i, vals, done)
		acc = m40fp_mod(acc*7+v, 1000003)
	}
	return acc
}

func m40fp_buildSheet(n int) []m40fp_Formula {
	sheet := make([]m40fp_Formula, n)
	for i := 0; i < n; i++ {
		if i < 20 {
			sheet[i] = &m40fp_FConst{3 + (i*11+5)%47}
		} else {
			switch i % 5 {
			case 0:
				sheet[i] = &m40fp_FAdd{
					a: &m40fp_FRef{i - 1},
					b: &m40fp_FMul{a: &m40fp_FRef{i - 7}, b: &m40fp_FConst{3}},
				}
			case 1:
				lo := i - 8
				if lo < 0 {
					lo = 0
				}
				sheet[i] = &m40fp_FSumRange{lo: lo, hi: i - 1}
			case 2:
				sheet[i] = &m40fp_FIfPos{
					c: &m40fp_FRef{i - 3},
					t: &m40fp_FAdd{a: &m40fp_FRef{i - 2}, b: &m40fp_FConst{11}},
					e: &m40fp_FMul{a: &m40fp_FRef{i - 5}, b: &m40fp_FConst{2}},
				}
			case 3:
				sheet[i] = &m40fp_FMul{
					a: &m40fp_FRef{(i * 3) % i},
					b: &m40fp_FAdd{a: &m40fp_FRef{i - 1}, b: &m40fp_FConst{1}},
				}
			default:
				lo := i - 5
				if lo < 0 {
					lo = 0
				}
				sheet[i] = &m40fp_FAdd{
					a: &m40fp_FSumRange{lo: lo, hi: i - 1},
					b: &m40fp_FRef{i - 9},
				}
			}
		}
	}
	return sheet
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		sheet := m40fp_buildSheet(n)
		return func(count int) int {
			return m40fp_evalSheet(sheet[:count])
		}
	}
}
