// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusDeriv6FFICheatcode

const (
	m02imp_val uint8 = 0
	m02imp_var uint8 = 1
	m02imp_add uint8 = 2
	m02imp_mul uint8 = 3
	m02imp_pow uint8 = 4
	m02imp_ln  uint8 = 5
)

type m02imp_expr struct {
	tag uint8
	val int
	a   int32
	b   int32
}

type m02imp_arena struct {
	pool []m02imp_expr
}

func m02imp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func (ar *m02imp_arena) mk(tag uint8, val int, a, b int32) int32 {
	id := int32(len(ar.pool))
	ar.pool = append(ar.pool, m02imp_expr{tag: tag, val: val, a: a, b: b})
	return id
}

func m02imp_pown(a, n int) int {
	acc := 1
	for n > 0 {
		acc = m02imp_mod(acc*a, 1000003)
		n--
	}
	return acc
}

func (ar *m02imp_arena) add(a, b int32) int32 {
	ea, eb := ar.pool[a], ar.pool[b]
	if ea.tag == m02imp_val && eb.tag == m02imp_val {
		return ar.mk(m02imp_val, m02imp_mod(ea.val+eb.val, 1000003), 0, 0)
	}
	if ea.tag == m02imp_val && ea.val == 0 {
		return b
	}
	if eb.tag == m02imp_val && eb.val == 0 {
		return a
	}
	if eb.tag == m02imp_val {
		return ar.add(b, a)
	}
	if ea.tag == m02imp_val && eb.tag == m02imp_add && ar.pool[eb.a].tag == m02imp_val {
		c := ar.mk(m02imp_val, m02imp_mod(ea.val+ar.pool[eb.a].val, 1000003), 0, 0)
		return ar.add(c, eb.b)
	}
	if eb.tag == m02imp_add && ar.pool[eb.a].tag == m02imp_val {
		return ar.add(eb.a, ar.add(a, eb.b))
	}
	if ea.tag == m02imp_add {
		return ar.add(ea.a, ar.add(ea.b, b))
	}
	return ar.mk(m02imp_add, 0, a, b)
}

func (ar *m02imp_arena) mul(a, b int32) int32 {
	ea, eb := ar.pool[a], ar.pool[b]
	if ea.tag == m02imp_val && eb.tag == m02imp_val {
		return ar.mk(m02imp_val, m02imp_mod(ea.val*eb.val, 1000003), 0, 0)
	}
	if (ea.tag == m02imp_val && ea.val == 0) || (eb.tag == m02imp_val && eb.val == 0) {
		return ar.mk(m02imp_val, 0, 0, 0)
	}
	if ea.tag == m02imp_val && ea.val == 1 {
		return b
	}
	if eb.tag == m02imp_val && eb.val == 1 {
		return a
	}
	if eb.tag == m02imp_val {
		return ar.mul(b, a)
	}
	if ea.tag == m02imp_val && eb.tag == m02imp_mul && ar.pool[eb.a].tag == m02imp_val {
		c := ar.mk(m02imp_val, m02imp_mod(ea.val*ar.pool[eb.a].val, 1000003), 0, 0)
		return ar.mul(c, eb.b)
	}
	if eb.tag == m02imp_mul && ar.pool[eb.a].tag == m02imp_val {
		return ar.mul(eb.a, ar.mul(a, eb.b))
	}
	if ea.tag == m02imp_mul {
		return ar.mul(ea.a, ar.mul(ea.b, b))
	}
	return ar.mk(m02imp_mul, 0, a, b)
}

func (ar *m02imp_arena) pow(a, b int32) int32 {
	ea, eb := ar.pool[a], ar.pool[b]
	if ea.tag == m02imp_val && eb.tag == m02imp_val {
		return ar.mk(m02imp_val, m02imp_pown(ea.val, eb.val), 0, 0)
	}
	if eb.tag == m02imp_val && eb.val == 0 {
		return ar.mk(m02imp_val, 1, 0, 0)
	}
	if eb.tag == m02imp_val && eb.val == 1 {
		return a
	}
	if ea.tag == m02imp_val && ea.val == 0 {
		return ar.mk(m02imp_val, 0, 0, 0)
	}
	return ar.mk(m02imp_pow, 0, a, b)
}

func (ar *m02imp_arena) ln(a int32) int32 {
	if ar.pool[a].tag == m02imp_val && ar.pool[a].val == 1 {
		return ar.mk(m02imp_val, 0, 0, 0)
	}
	return ar.mk(m02imp_ln, 0, a, 0)
}

func (ar *m02imp_arena) deriv(x int, id int32) int32 {
	e := ar.pool[id]
	switch e.tag {
	case m02imp_val:
		return ar.mk(m02imp_val, 0, 0, 0)
	case m02imp_var:
		if e.val == x {
			return ar.mk(m02imp_val, 1, 0, 0)
		}
		return ar.mk(m02imp_val, 0, 0, 0)
	case m02imp_add:
		da := ar.deriv(x, e.a)
		db := ar.deriv(x, e.b)
		return ar.add(da, db)
	case m02imp_mul:
		db := ar.deriv(x, e.b)
		da := ar.deriv(x, e.a)
		return ar.add(ar.mul(e.a, db), ar.mul(e.b, da))
	case m02imp_pow:
		p1 := ar.pow(e.a, e.b)
		da := ar.deriv(x, e.a)
		neg1 := ar.mk(m02imp_val, -1, 0, 0)
		t1 := ar.mul(ar.mul(e.b, da), ar.pow(e.a, neg1))
		db := ar.deriv(x, e.b)
		t2 := ar.mul(ar.ln(e.a), db)
		return ar.mul(p1, ar.add(t1, t2))
	default:
		da := ar.deriv(x, e.a)
		neg1 := ar.mk(m02imp_val, -1, 0, 0)
		return ar.mul(da, ar.pow(e.a, neg1))
	}
}

func (ar *m02imp_arena) count(id int32) int {
	e := ar.pool[id]
	switch e.tag {
	case m02imp_val, m02imp_var:
		return 1
	case m02imp_ln:
		return 1 + ar.count(e.a)
	default:
		return 1 + ar.count(e.a) + ar.count(e.b)
	}
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		arena := m02imp_arena{pool: make([]m02imp_expr, 0, 200000)}
		return func(n int) int {
			arena.pool = arena.pool[:0]
			v1 := arena.mk(m02imp_var, 1, 0, 0)
			v2 := arena.mk(m02imp_var, 1, 0, 0)
			e := arena.mk(m02imp_pow, 0, v1, v2)
			acc := 0
			for i := 0; i < n; i++ {
				e = arena.deriv(1, e)
				acc = (acc*31 + arena.count(e)) % 1000003
			}
			return acc
		}
	}
}
