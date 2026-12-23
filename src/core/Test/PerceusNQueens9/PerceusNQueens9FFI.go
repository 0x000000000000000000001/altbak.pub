// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusNQueens9FFI

type m04fp_intList struct {
	head int
	tail *m04fp_intList
}

type m04fp_solList struct {
	head *m04fp_intList
	tail *m04fp_solList
}

func m04fp_safe(queen, diag int, qs *m04fp_intList) bool {
	if qs == nil {
		return true
	}
	q := qs.head
	return queen != q && queen != q+diag && queen != q-diag && m04fp_safe(queen, diag+1, qs.tail)
}

func m04fp_appendSafe(k int, soln *m04fp_intList, solns *m04fp_solList) *m04fp_solList {
	if k <= 0 {
		return solns
	}
	if m04fp_safe(k, 1, soln) {
		return m04fp_appendSafe(k-1, soln, &m04fp_solList{
			head: &m04fp_intList{head: k, tail: soln},
			tail: solns,
		})
	}
	return m04fp_appendSafe(k-1, soln, solns)
}

func m04fp_extend(n int, acc, solns *m04fp_solList) *m04fp_solList {
	if solns == nil {
		return acc
	}
	return m04fp_extend(n, m04fp_appendSafe(n, solns.head, acc), solns.tail)
}

func m04fp_findSolutions(n, k int) *m04fp_solList {
	if k == 0 {
		return &m04fp_solList{head: nil, tail: nil}
	}
	return m04fp_extend(n, nil, m04fp_findSolutions(n, k-1))
}

func m04fp_countList(acc int, xs *m04fp_solList) int {
	if xs == nil {
		return acc
	}
	return m04fp_countList(acc+1, xs.tail)
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(n int) int {
			return m04fp_countList(0, m04fp_findSolutions(n, n))
		}
	}
}
