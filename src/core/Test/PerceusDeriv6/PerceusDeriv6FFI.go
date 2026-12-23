// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusDeriv6FFI

type m02fp_tag uint8

const (
	m02fp_val m02fp_tag = iota
	m02fp_var
	m02fp_add
	m02fp_mul
	m02fp_pow
	m02fp_ln
)

type m02fp_expr struct {
	tag m02fp_tag
	val int
	a   *m02fp_expr
	b   *m02fp_expr
}

func m02fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m02fp_pownGo(a, k, acc int) int {
	if k <= 0 {
		return acc
	}
	return m02fp_pownGo(a, k-1, m02fp_mod(acc*a, 1000003))
}

func m02fp_pown(a, n int) int {
	return m02fp_pownGo(a, n, 1)
}

func m02fp_addE(a, b *m02fp_expr) *m02fp_expr {
	if a.tag == m02fp_val && b.tag == m02fp_val {
		return &m02fp_expr{tag: m02fp_val, val: m02fp_mod(a.val+b.val, 1000003)}
	}
	if a.tag == m02fp_val && a.val == 0 {
		return b
	}
	if b.tag == m02fp_val && b.val == 0 {
		return a
	}
	if b.tag == m02fp_val {
		return m02fp_addE(b, a)
	}
	if a.tag == m02fp_val && b.tag == m02fp_add && b.a.tag == m02fp_val {
		return m02fp_addE(&m02fp_expr{tag: m02fp_val, val: m02fp_mod(a.val+b.a.val, 1000003)}, b.b)
	}
	if b.tag == m02fp_add && b.a.tag == m02fp_val {
		return m02fp_addE(b.a, m02fp_addE(a, b.b))
	}
	if a.tag == m02fp_add {
		return m02fp_addE(a.a, m02fp_addE(a.b, b))
	}
	return &m02fp_expr{tag: m02fp_add, a: a, b: b}
}

func m02fp_mulE(a, b *m02fp_expr) *m02fp_expr {
	if a.tag == m02fp_val && b.tag == m02fp_val {
		return &m02fp_expr{tag: m02fp_val, val: m02fp_mod(a.val*b.val, 1000003)}
	}
	if (a.tag == m02fp_val && a.val == 0) || (b.tag == m02fp_val && b.val == 0) {
		return &m02fp_expr{tag: m02fp_val, val: 0}
	}
	if a.tag == m02fp_val && a.val == 1 {
		return b
	}
	if b.tag == m02fp_val && b.val == 1 {
		return a
	}
	if b.tag == m02fp_val {
		return m02fp_mulE(b, a)
	}
	if a.tag == m02fp_val && b.tag == m02fp_mul && b.a.tag == m02fp_val {
		return m02fp_mulE(&m02fp_expr{tag: m02fp_val, val: m02fp_mod(a.val*b.a.val, 1000003)}, b.b)
	}
	if b.tag == m02fp_mul && b.a.tag == m02fp_val {
		return m02fp_mulE(b.a, m02fp_mulE(a, b.b))
	}
	if a.tag == m02fp_mul {
		return m02fp_mulE(a.a, m02fp_mulE(a.b, b))
	}
	return &m02fp_expr{tag: m02fp_mul, a: a, b: b}
}

func m02fp_powE(a, b *m02fp_expr) *m02fp_expr {
	if a.tag == m02fp_val && b.tag == m02fp_val {
		return &m02fp_expr{tag: m02fp_val, val: m02fp_pown(a.val, b.val)}
	}
	if b.tag == m02fp_val && b.val == 0 {
		return &m02fp_expr{tag: m02fp_val, val: 1}
	}
	if b.tag == m02fp_val && b.val == 1 {
		return a
	}
	if a.tag == m02fp_val && a.val == 0 {
		return &m02fp_expr{tag: m02fp_val, val: 0}
	}
	return &m02fp_expr{tag: m02fp_pow, a: a, b: b}
}

func m02fp_lnE(f *m02fp_expr) *m02fp_expr {
	if f.tag == m02fp_val && f.val == 1 {
		return &m02fp_expr{tag: m02fp_val, val: 0}
	}
	return &m02fp_expr{tag: m02fp_ln, a: f}
}

func m02fp_d(x int, e *m02fp_expr) *m02fp_expr {
	switch e.tag {
	case m02fp_val:
		return &m02fp_expr{tag: m02fp_val, val: 0}
	case m02fp_var:
		if x == e.val {
			return &m02fp_expr{tag: m02fp_val, val: 1}
		}
		return &m02fp_expr{tag: m02fp_val, val: 0}
	case m02fp_add:
		return m02fp_addE(m02fp_d(x, e.a), m02fp_d(x, e.b))
	case m02fp_mul:
		return m02fp_addE(m02fp_mulE(e.a, m02fp_d(x, e.b)), m02fp_mulE(e.b, m02fp_d(x, e.a)))
	case m02fp_pow:
		return m02fp_mulE(
			m02fp_powE(e.a, e.b),
			m02fp_addE(
				m02fp_mulE(m02fp_mulE(e.b, m02fp_d(x, e.a)), m02fp_powE(e.a, &m02fp_expr{tag: m02fp_val, val: -1})),
				m02fp_mulE(m02fp_lnE(e.a), m02fp_d(x, e.b)),
			),
		)
	default:
		return m02fp_mulE(m02fp_d(x, e.a), m02fp_powE(e.a, &m02fp_expr{tag: m02fp_val, val: -1}))
	}
}

func m02fp_countNodes(e *m02fp_expr) int {
	switch e.tag {
	case m02fp_val, m02fp_var:
		return 1
	case m02fp_ln:
		return 1 + m02fp_countNodes(e.a)
	default:
		return 1 + m02fp_countNodes(e.a) + m02fp_countNodes(e.b)
	}
}

func m02fp_nest(i int, e *m02fp_expr, acc int) int {
	if i <= 0 {
		return acc
	}
	eNext := m02fp_d(1, e)
	c := m02fp_countNodes(eNext)
	return m02fp_nest(i-1, eNext, m02fp_mod(acc*31+c, 1000003))
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(n int) int {
			init := &m02fp_expr{
				tag: m02fp_pow,
				a:   &m02fp_expr{tag: m02fp_var, val: 1},
				b:   &m02fp_expr{tag: m02fp_var, val: 1},
			}
			return m02fp_nest(n, init, 0)
		}
	}
}
