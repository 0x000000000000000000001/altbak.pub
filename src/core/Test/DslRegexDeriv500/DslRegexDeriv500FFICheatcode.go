// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DslRegexDeriv500FFICheatcode

const (
	m09imp_empty uint8 = 0
	m09imp_eps   uint8 = 1
	m09imp_lit   uint8 = 2
	m09imp_alt   uint8 = 3
	m09imp_seq   uint8 = 4
	m09imp_star  uint8 = 5
)

type m09imp_rx struct {
	tag uint8
	ch  byte
	a   int32
	b   int32
}

type m09imp_arena struct {
	pool []m09imp_rx
}

func (ar *m09imp_arena) mk(tag uint8, ch byte, a, b int32) int32 {
	id := int32(len(ar.pool))
	ar.pool = append(ar.pool, m09imp_rx{tag: tag, ch: ch, a: a, b: b})
	return id
}

func (ar *m09imp_arena) eq(x, y int32) bool {
	if x == y {
		return true
	}
	nx, ny := ar.pool[x], ar.pool[y]
	if nx.tag != ny.tag {
		return false
	}
	switch nx.tag {
	case m09imp_empty, m09imp_eps:
		return true
	case m09imp_lit:
		return nx.ch == ny.ch
	case m09imp_star:
		return ar.eq(nx.a, ny.a)
	default:
		return ar.eq(nx.a, ny.a) && ar.eq(nx.b, ny.b)
	}
}

func (ar *m09imp_arena) nullable(id int32) bool {
	r := ar.pool[id]
	switch r.tag {
	case m09imp_empty, m09imp_lit:
		return false
	case m09imp_eps, m09imp_star:
		return true
	case m09imp_alt:
		return ar.nullable(r.a) || ar.nullable(r.b)
	default:
		return ar.nullable(r.a) && ar.nullable(r.b)
	}
}

func (ar *m09imp_arena) alt(a, b int32) int32 {
	if ar.pool[a].tag == m09imp_empty {
		return b
	}
	if ar.pool[b].tag == m09imp_empty {
		return a
	}
	if ar.eq(a, b) {
		return a
	}
	return ar.mk(m09imp_alt, 0, a, b)
}

func (ar *m09imp_arena) seq(a, b int32) int32 {
	if ar.pool[a].tag == m09imp_empty || ar.pool[b].tag == m09imp_empty {
		return ar.mk(m09imp_empty, 0, 0, 0)
	}
	if ar.pool[a].tag == m09imp_eps {
		return b
	}
	if ar.pool[b].tag == m09imp_eps {
		return a
	}
	return ar.mk(m09imp_seq, 0, a, b)
}

func (ar *m09imp_arena) deriv(c byte, id int32) int32 {
	r := ar.pool[id]
	switch r.tag {
	case m09imp_empty, m09imp_eps:
		return ar.mk(m09imp_empty, 0, 0, 0)
	case m09imp_lit:
		if r.ch == c {
			return ar.mk(m09imp_eps, 0, 0, 0)
		}
		return ar.mk(m09imp_empty, 0, 0, 0)
	case m09imp_alt:
		da := ar.deriv(c, r.a)
		db := ar.deriv(c, r.b)
		return ar.alt(da, db)
	case m09imp_seq:
		da := ar.seq(ar.deriv(c, r.a), r.b)
		if ar.nullable(r.a) {
			return ar.alt(da, ar.deriv(c, r.b))
		}
		return da
	default:
		return ar.seq(ar.deriv(c, r.a), id)
	}
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		bodies := [5]string{"aababbaaba", "bbbaabaaab", "abababbbaa", "aaaaaaaaab", "bababababb"}
		samples := make([]string, size)
		for i := 0; i < size; i++ {
			if i%2 == 0 {
				samples[i] = bodies[i%5] + "ab"
			} else {
				samples[i] = "ba" + bodies[i%5]
			}
		}
		arena := m09imp_arena{pool: make([]m09imp_rx, 0, 32768)}
		return func(count int) int {
			acc := 0
			for i := 0; i < count; i++ {
				arena.pool = arena.pool[:0]
				la := arena.mk(m09imp_lit, 'a', 0, 0)
				lb := arena.mk(m09imp_lit, 'b', 0, 0)
				ab := arena.mk(m09imp_star, 0, arena.mk(m09imp_alt, 0, la, lb), 0)
				p4 := arena.mk(m09imp_seq, 0, arena.mk(m09imp_lit, 'b', 0, 0), ab)
				p3 := arena.mk(m09imp_seq, 0, arena.mk(m09imp_lit, 'b', 0, 0), p4)
				p2 := arena.mk(m09imp_seq, 0, arena.mk(m09imp_lit, 'a', 0, 0), p3)
				cur := arena.mk(m09imp_seq, 0, ab, p2)
				s := samples[i]
				for j := 0; j < len(s) && arena.pool[cur].tag != m09imp_empty; j++ {
					cur = arena.deriv(s[j], cur)
				}
				if arena.pool[cur].tag != m09imp_empty && arena.nullable(cur) {
					acc = (acc*3 + 1) % 1000003
				} else {
					acc = (acc * 3) % 1000003
				}
			}
			return acc
		}
	}
}
