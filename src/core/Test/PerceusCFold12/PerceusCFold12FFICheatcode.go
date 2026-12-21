// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusCFold12FFICheatcode

const (
	m03imp_var uint8 = 0
	m03imp_val uint8 = 1
	m03imp_add uint8 = 2
	m03imp_mul uint8 = 3
)

type m03imp_expr struct {
	tag uint8
	val int
	l   int32
	r   int32
}

type m03imp_arena struct {
	pool []m03imp_expr
}

func (ar *m03imp_arena) mk(tag uint8, val int, l, r int32) int32 {
	id := int32(len(ar.pool))
	ar.pool = append(ar.pool, m03imp_expr{tag: tag, val: val, l: l, r: r})
	return id
}

func (ar *m03imp_arena) build(n, v int) int32 {
	if n == 0 {
		if v == 0 {
			return ar.mk(m03imp_var, 1, 0, 0)
		}
		return ar.mk(m03imp_val, v, 0, 0)
	}
	vDown := v - 1
	if vDown < 0 {
		vDown = 0
	}
	l := ar.build(n-1, v+1)
	r := ar.build(n-1, vDown)
	return ar.mk(m03imp_add, 0, l, r)
}

func (ar *m03imp_arena) appendAdd(e1, e2 int32) int32 {
	n1 := ar.pool[e1]
	if n1.tag == m03imp_add {
		nr := ar.appendAdd(n1.r, e2)
		return ar.mk(m03imp_add, 0, n1.l, nr)
	}
	return ar.mk(m03imp_add, 0, e1, e2)
}

func (ar *m03imp_arena) appendMul(e1, e2 int32) int32 {
	n1 := ar.pool[e1]
	if n1.tag == m03imp_mul {
		nr := ar.appendMul(n1.r, e2)
		return ar.mk(m03imp_mul, 0, n1.l, nr)
	}
	return ar.mk(m03imp_mul, 0, e1, e2)
}

func (ar *m03imp_arena) reassoc(id int32) int32 {
	e := ar.pool[id]
	if e.tag == m03imp_add {
		l := ar.reassoc(e.l)
		r := ar.reassoc(e.r)
		return ar.appendAdd(l, r)
	}
	if e.tag == m03imp_mul {
		l := ar.reassoc(e.l)
		r := ar.reassoc(e.r)
		return ar.appendMul(l, r)
	}
	return id
}

func (ar *m03imp_arena) fold(id int32) int32 {
	e := ar.pool[id]
	if e.tag == m03imp_add {
		a := ar.fold(e.l)
		b := ar.fold(e.r)
		na, nb := ar.pool[a], ar.pool[b]
		if na.tag == m03imp_val && nb.tag == m03imp_val {
			return ar.mk(m03imp_val, (na.val+nb.val)%1000003, 0, 0)
		}
		if na.tag == m03imp_val && nb.tag == m03imp_add && ar.pool[nb.r].tag == m03imp_val {
			c := ar.mk(m03imp_val, (na.val+ar.pool[nb.r].val)%1000003, 0, 0)
			return ar.mk(m03imp_add, 0, c, nb.l)
		}
		if na.tag == m03imp_val && nb.tag == m03imp_add && ar.pool[nb.l].tag == m03imp_val {
			c := ar.mk(m03imp_val, (na.val+ar.pool[nb.l].val)%1000003, 0, 0)
			return ar.mk(m03imp_add, 0, c, nb.r)
		}
		return ar.mk(m03imp_add, 0, a, b)
	}
	if e.tag == m03imp_mul {
		a := ar.fold(e.l)
		b := ar.fold(e.r)
		na, nb := ar.pool[a], ar.pool[b]
		if na.tag == m03imp_val && nb.tag == m03imp_val {
			return ar.mk(m03imp_val, (na.val*nb.val)%1000003, 0, 0)
		}
		if na.tag == m03imp_val && nb.tag == m03imp_mul && ar.pool[nb.r].tag == m03imp_val {
			c := ar.mk(m03imp_val, (na.val*ar.pool[nb.r].val)%1000003, 0, 0)
			return ar.mk(m03imp_mul, 0, c, nb.l)
		}
		if na.tag == m03imp_val && nb.tag == m03imp_mul && ar.pool[nb.l].tag == m03imp_val {
			c := ar.mk(m03imp_val, (na.val*ar.pool[nb.l].val)%1000003, 0, 0)
			return ar.mk(m03imp_mul, 0, c, nb.r)
		}
		return ar.mk(m03imp_mul, 0, a, b)
	}
	return id
}

func (ar *m03imp_arena) eval(id int32) int {
	e := ar.pool[id]
	if e.tag == m03imp_var {
		return 0
	}
	if e.tag == m03imp_val {
		return e.val
	}
	if e.tag == m03imp_add {
		return (ar.eval(e.l) + ar.eval(e.r)) % 1000003
	}
	return (ar.eval(e.l) * ar.eval(e.r)) % 1000003
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		arena := m03imp_arena{pool: make([]m03imp_expr, 0, 200000)}
		return func(n int) int {
			arena.pool = arena.pool[:0]
			e := arena.build(n, 1)
			v1 := arena.eval(e)
			v2 := arena.eval(arena.fold(arena.reassoc(e)))
			return (v1*3 + v2) % 1000003
		}
	}
}
