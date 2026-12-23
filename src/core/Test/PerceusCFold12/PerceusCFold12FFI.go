// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusCFold12FFI

type m03fp_tag uint8

const (
	m03fp_var m03fp_tag = iota
	m03fp_val
	m03fp_add
	m03fp_mul
)

type m03fp_expr struct {
	tag m03fp_tag
	val int
	l   *m03fp_expr
	r   *m03fp_expr
}

func m03fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m03fp_mkExpr(n, v int) *m03fp_expr {
	if n == 0 {
		if v == 0 {
			return &m03fp_expr{tag: m03fp_var, val: 1}
		}
		return &m03fp_expr{tag: m03fp_val, val: v}
	}
	vDown := v - 1
	if vDown < 0 {
		vDown = 0
	}
	return &m03fp_expr{
		tag: m03fp_add,
		l:   m03fp_mkExpr(n-1, v+1),
		r:   m03fp_mkExpr(n-1, vDown),
	}
}

func m03fp_appendAdd(e1, e2 *m03fp_expr) *m03fp_expr {
	if e1.tag == m03fp_add {
		return &m03fp_expr{tag: m03fp_add, l: e1.l, r: m03fp_appendAdd(e1.r, e2)}
	}
	return &m03fp_expr{tag: m03fp_add, l: e1, r: e2}
}

func m03fp_appendMul(e1, e2 *m03fp_expr) *m03fp_expr {
	if e1.tag == m03fp_mul {
		return &m03fp_expr{tag: m03fp_mul, l: e1.l, r: m03fp_appendMul(e1.r, e2)}
	}
	return &m03fp_expr{tag: m03fp_mul, l: e1, r: e2}
}

func m03fp_reassoc(e *m03fp_expr) *m03fp_expr {
	switch e.tag {
	case m03fp_add:
		return m03fp_appendAdd(m03fp_reassoc(e.l), m03fp_reassoc(e.r))
	case m03fp_mul:
		return m03fp_appendMul(m03fp_reassoc(e.l), m03fp_reassoc(e.r))
	default:
		return e
	}
}

func m03fp_constFolding(e *m03fp_expr) *m03fp_expr {
	switch e.tag {
	case m03fp_add:
		a := m03fp_constFolding(e.l)
		b := m03fp_constFolding(e.r)
		if a.tag == m03fp_val && b.tag == m03fp_val {
			return &m03fp_expr{tag: m03fp_val, val: m03fp_mod(a.val+b.val, 1000003)}
		}
		if a.tag == m03fp_val && b.tag == m03fp_add && b.r.tag == m03fp_val {
			return &m03fp_expr{tag: m03fp_add, l: &m03fp_expr{tag: m03fp_val, val: m03fp_mod(a.val+b.r.val, 1000003)}, r: b.l}
		}
		if a.tag == m03fp_val && b.tag == m03fp_add && b.l.tag == m03fp_val {
			return &m03fp_expr{tag: m03fp_add, l: &m03fp_expr{tag: m03fp_val, val: m03fp_mod(a.val+b.l.val, 1000003)}, r: b.r}
		}
		return &m03fp_expr{tag: m03fp_add, l: a, r: b}
	case m03fp_mul:
		a := m03fp_constFolding(e.l)
		b := m03fp_constFolding(e.r)
		if a.tag == m03fp_val && b.tag == m03fp_val {
			return &m03fp_expr{tag: m03fp_val, val: m03fp_mod(a.val*b.val, 1000003)}
		}
		if a.tag == m03fp_val && b.tag == m03fp_mul && b.r.tag == m03fp_val {
			return &m03fp_expr{tag: m03fp_mul, l: &m03fp_expr{tag: m03fp_val, val: m03fp_mod(a.val*b.r.val, 1000003)}, r: b.l}
		}
		if a.tag == m03fp_val && b.tag == m03fp_mul && b.l.tag == m03fp_val {
			return &m03fp_expr{tag: m03fp_mul, l: &m03fp_expr{tag: m03fp_val, val: m03fp_mod(a.val*b.l.val, 1000003)}, r: b.r}
		}
		return &m03fp_expr{tag: m03fp_mul, l: a, r: b}
	default:
		return e
	}
}

func m03fp_eval(e *m03fp_expr) int {
	switch e.tag {
	case m03fp_var:
		return 0
	case m03fp_val:
		return e.val
	case m03fp_add:
		return m03fp_mod(m03fp_eval(e.l)+m03fp_eval(e.r), 1000003)
	default:
		return m03fp_mod(m03fp_eval(e.l)*m03fp_eval(e.r), 1000003)
	}
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(n int) int {
			e := m03fp_mkExpr(n, 1)
			v1 := m03fp_eval(e)
			v2 := m03fp_eval(m03fp_constFolding(m03fp_reassoc(e)))
			return m03fp_mod(v1*3+v2, 1000003)
		}
	}
}
