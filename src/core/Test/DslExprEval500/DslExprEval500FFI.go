// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DslExprEval500FFI

import (
	"strconv"
)

type m08fp_tag uint8

const (
	m08fp_lit m08fp_tag = iota
	m08fp_var
	m08fp_add
	m08fp_sub
	m08fp_mul
	m08fp_let
	m08fp_ifPos
)

type m08fp_expr struct {
	tag  m08fp_tag
	num  int
	name string
	a    *m08fp_expr
	b    *m08fp_expr
	c    *m08fp_expr
}

type m08fp_env struct {
	key   string
	val   int
	left  *m08fp_env
	right *m08fp_env
}

func m08fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m08fp_envInsert(k string, v int, m *m08fp_env) *m08fp_env {
	if m == nil {
		return &m08fp_env{key: k, val: v}
	}
	if k < m.key {
		return &m08fp_env{key: m.key, val: m.val, left: m08fp_envInsert(k, v, m.left), right: m.right}
	}
	if k > m.key {
		return &m08fp_env{key: m.key, val: m.val, left: m.left, right: m08fp_envInsert(k, v, m.right)}
	}
	return &m08fp_env{key: k, val: v, left: m.left, right: m.right}
}

func m08fp_envLookup(k string, m *m08fp_env) (int, bool) {
	if m == nil {
		return 0, false
	}
	if k < m.key {
		return m08fp_envLookup(k, m.left)
	}
	if k > m.key {
		return m08fp_envLookup(k, m.right)
	}
	return m.val, true
}

func m08fp_isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func m08fp_isAlpha(c byte) bool {
	return c >= 'a' && c <= 'z'
}

func m08fp_skipWs(s string, i int) int {
	if i < len(s) && s[i] == ' ' {
		return m08fp_skipWs(s, i+1)
	}
	return i
}

func m08fp_parseNum(s string, i, acc int) (int, int) {
	if i < len(s) && m08fp_isDigit(s[i]) {
		return m08fp_parseNum(s, i+1, acc*10+int(s[i]-'0'))
	}
	return acc, i
}

func m08fp_parseIdent(s string, start, i int) (string, int) {
	if i < len(s) && (m08fp_isAlpha(s[i]) || m08fp_isDigit(s[i])) {
		return m08fp_parseIdent(s, start, i+1)
	}
	return s[start:i], i
}

func m08fp_parseExpr(s string, i0 int) (*m08fp_expr, int) {
	i := m08fp_skipWs(s, i0)
	if i+4 <= len(s) && s[i:i+4] == "let " {
		start := m08fp_skipWs(s, i+4)
		name, i1 := m08fp_parseIdent(s, start, start)
		iEq := m08fp_skipWs(s, i1)
		rhs, i2 := m08fp_parseExpr(s, iEq+1)
		iIn := m08fp_skipWs(s, i2)
		body, i3 := m08fp_parseExpr(s, iIn+3)
		return &m08fp_expr{tag: m08fp_let, name: name, a: rhs, b: body}, i3
	}
	if i+3 <= len(s) && s[i:i+3] == "if " {
		cond, i1 := m08fp_parseExpr(s, i+3)
		iQ := m08fp_skipWs(s, i1)
		tBr, i2 := m08fp_parseExpr(s, iQ+1)
		iC := m08fp_skipWs(s, i2)
		fBr, i3 := m08fp_parseExpr(s, iC+1)
		return &m08fp_expr{tag: m08fp_ifPos, a: cond, b: tBr, c: fBr}, i3
	}
	return m08fp_parseAdd(s, i)
}

func m08fp_parseAddGo(s string, acc *m08fp_expr, i int) (*m08fp_expr, int) {
	j := m08fp_skipWs(s, i)
	if j < len(s) {
		if s[j] == '+' {
			rhs, k := m08fp_parseMul(s, j+1)
			return m08fp_parseAddGo(s, &m08fp_expr{tag: m08fp_add, a: acc, b: rhs}, k)
		}
		if s[j] == '-' {
			rhs, k := m08fp_parseMul(s, j+1)
			return m08fp_parseAddGo(s, &m08fp_expr{tag: m08fp_sub, a: acc, b: rhs}, k)
		}
	}
	return acc, j
}

func m08fp_parseAdd(s string, i0 int) (*m08fp_expr, int) {
	lhs, i1 := m08fp_parseMul(s, i0)
	return m08fp_parseAddGo(s, lhs, i1)
}

func m08fp_parseMulGo(s string, acc *m08fp_expr, i int) (*m08fp_expr, int) {
	j := m08fp_skipWs(s, i)
	if j < len(s) && s[j] == '*' {
		rhs, k := m08fp_parseAtom(s, j+1)
		return m08fp_parseMulGo(s, &m08fp_expr{tag: m08fp_mul, a: acc, b: rhs}, k)
	}
	return acc, j
}

func m08fp_parseMul(s string, i0 int) (*m08fp_expr, int) {
	lhs, i1 := m08fp_parseAtom(s, i0)
	return m08fp_parseMulGo(s, lhs, i1)
}

func m08fp_parseAtom(s string, i0 int) (*m08fp_expr, int) {
	i := m08fp_skipWs(s, i0)
	if i < len(s) {
		c := s[i]
		if c == '(' {
			e, i1 := m08fp_parseExpr(s, i+1)
			i2 := m08fp_skipWs(s, i1)
			return e, i2 + 1
		}
		if m08fp_isDigit(c) {
			n, i1 := m08fp_parseNum(s, i, 0)
			return &m08fp_expr{tag: m08fp_lit, num: n}, i1
		}
		if m08fp_isAlpha(c) {
			name, i1 := m08fp_parseIdent(s, i, i)
			return &m08fp_expr{tag: m08fp_var, name: name}, i1
		}
	}
	return &m08fp_expr{tag: m08fp_lit, num: 0}, i
}

func m08fp_eval(env *m08fp_env, e *m08fp_expr) int {
	switch e.tag {
	case m08fp_lit:
		return e.num
	case m08fp_var:
		if v, ok := m08fp_envLookup(e.name, env); ok {
			return v
		}
		return 0
	case m08fp_add:
		return m08fp_mod(m08fp_eval(env, e.a)+m08fp_eval(env, e.b), 1000003)
	case m08fp_sub:
		return m08fp_mod(m08fp_eval(env, e.a)-m08fp_eval(env, e.b)+1000003, 1000003)
	case m08fp_mul:
		return m08fp_mod(m08fp_eval(env, e.a)*m08fp_eval(env, e.b), 1000003)
	case m08fp_let:
		v := m08fp_eval(env, e.a)
		return m08fp_eval(m08fp_envInsert(e.name, v, env), e.b)
	default:
		if m08fp_eval(env, e.a) > 0 {
			return m08fp_eval(env, e.b)
		}
		return m08fp_eval(env, e.c)
	}
}

func m08fp_mkProgram(i int) string {
	a := strconv.Itoa(m08fp_mod(i*7+3, 41) + 1)
	b := strconv.Itoa(m08fp_mod(i*11+5, 29) + 1)
	c := strconv.Itoa(m08fp_mod(i*13+2, 19) + 1)
	return "let x = " + a + " * " + b + " + " + c +
		" in let y = x - " + b + " * 3 in if y ? (x + y) * " + c + " : x * 2 + " + a
}

func m08fp_foldl(f func(int, string) int, acc int, xs []string) int {
	for _, s := range xs {
		acc = f(acc, s)
	}
	return acc
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		progs := make([]string, size)
		for i := 0; i < size; i++ {
			progs[i] = m08fp_mkProgram(i)
		}
		return func(count int) int {
			return m08fp_foldl(func(acc int, src string) int {
				expr, _ := m08fp_parseExpr(src, 0)
				return m08fp_mod(acc*31+m08fp_eval(nil, expr), 1000003)
			}, 0, progs[:count])
		}
	}
}
