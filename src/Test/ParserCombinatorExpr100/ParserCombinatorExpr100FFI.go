// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ParserCombinatorExpr100FFI

import (
	"strconv"
)

type pceFFI_expr struct {
	tag  int
	v    int
	l, r *pceFFI_expr
}

func pceFFI_eval(e *pceFFI_expr) int {
	switch e.tag {
	case 0:
		return e.v
	case 1:
		return pceFFI_eval(e.l) + pceFFI_eval(e.r)
	case 2:
		return pceFFI_eval(e.l) - pceFFI_eval(e.r)
	default:
		return pceFFI_eval(e.l) * pceFFI_eval(e.r)
	}
}

func pceFFI_atom(s string, i int) (*pceFFI_expr, int, bool) {
	if i < len(s) && s[i] == '(' {
		e, j, ok := pceFFI_exprP(s, i+1)
		if ok && j < len(s) && s[j] == ')' {
			return e, j + 1, true
		}
		return nil, i, false
	}
	j, v := i, 0
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		v = v*10 + int(s[j]-'0')
		j++
	}
	if j == i {
		return nil, i, false
	}
	return &pceFFI_expr{tag: 0, v: v}, j, true
}

func pceFFI_term(s string, i int) (*pceFFI_expr, int, bool) {
	lhs, j, ok := pceFFI_atom(s, i)
	if !ok {
		return nil, i, false
	}
	for j < len(s) && s[j] == '*' {
		rhs, k, ok2 := pceFFI_atom(s, j+1)
		if !ok2 {
			break
		}
		lhs = &pceFFI_expr{tag: 3, l: lhs, r: rhs}
		j = k
	}
	return lhs, j, true
}

func pceFFI_exprP(s string, i int) (*pceFFI_expr, int, bool) {
	lhs, j, ok := pceFFI_term(s, i)
	if !ok {
		return nil, i, false
	}
	for j < len(s) && (s[j] == '+' || s[j] == '-') {
		tag := 1
		if s[j] == '-' {
			tag = 2
		}
		rhs, k, ok2 := pceFFI_term(s, j+1)
		if !ok2 {
			break
		}
		lhs = &pceFFI_expr{tag: tag, l: lhs, r: rhs}
		j = k
	}
	return lhs, j, true
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		exprs := make([]string, size)
		for i := 0; i < size; i++ {
			a := (i*7+3)%40 + 1
			b := (i*11+5)%30 + 1
			c := (i*13+2)%15 + 1
			d := (i*5+1)%12 + 1
			exprs[i] = "(" + strconv.Itoa(a) + "+" + strconv.Itoa(b) + ")*" + strconv.Itoa(c) + "-(" + strconv.Itoa(d) + "*" + strconv.Itoa(c+1) + "+" + strconv.Itoa(a) + ")+(" + strconv.Itoa(b) + "+" + strconv.Itoa(d) + ")*3"
		}
		return func(count int) int {
			acc := 0
			for i := 0; i < count; i++ {
				e, _, ok := pceFFI_exprP(exprs[i], 0)
				if ok {
					acc = ((acc+pceFFI_eval(e)+1000003)%1000003 + 1000003) % 1000003
				} else {
					acc--
				}
			}
			return acc
		}
	}
}
