// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_CacheLru2000FFI

type m21fp_op struct {
	isPut bool
	k, v  int
}

type m21fp_kvNode struct {
	k, val, tick, h, sz int
	l, r                *m21fp_kvNode
}

type m21fp_tkNode struct {
	tick, key, h int
	l, r         *m21fp_tkNode
}

type m21fp_state struct {
	cap, tick, acc int
	byKey          *m21fp_kvNode
	byTick         *m21fp_tkNode
}

func m21fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m21fp_kvH(t *m21fp_kvNode) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m21fp_kvSz(t *m21fp_kvNode) int {
	if t == nil {
		return 0
	}
	return t.sz
}

func m21fp_kvMk(k, val, tick int, l, r *m21fp_kvNode) *m21fp_kvNode {
	hl, hr := m21fp_kvH(l), m21fp_kvH(r)
	if hr > hl {
		hl = hr
	}
	return &m21fp_kvNode{k, val, tick, hl + 1, m21fp_kvSz(l) + 1 + m21fp_kvSz(r), l, r}
}

func m21fp_kvRotR(n *m21fp_kvNode) *m21fp_kvNode {
	l := n.l
	return m21fp_kvMk(l.k, l.val, l.tick, l.l, m21fp_kvMk(n.k, n.val, n.tick, l.r, n.r))
}

func m21fp_kvRotL(n *m21fp_kvNode) *m21fp_kvNode {
	r := n.r
	return m21fp_kvMk(r.k, r.val, r.tick, m21fp_kvMk(n.k, n.val, n.tick, n.l, r.l), r.r)
}

func m21fp_kvBal(k, val, tick int, l, r *m21fp_kvNode) *m21fp_kvNode {
	d := m21fp_kvH(l) - m21fp_kvH(r)
	if d > 1 {
		if m21fp_kvH(l.l) >= m21fp_kvH(l.r) {
			return m21fp_kvRotR(m21fp_kvMk(k, val, tick, l, r))
		}
		return m21fp_kvRotR(m21fp_kvMk(k, val, tick, m21fp_kvRotL(l), r))
	}
	if d < -1 {
		if m21fp_kvH(r.r) >= m21fp_kvH(r.l) {
			return m21fp_kvRotL(m21fp_kvMk(k, val, tick, l, r))
		}
		return m21fp_kvRotL(m21fp_kvMk(k, val, tick, l, m21fp_kvRotR(r)))
	}
	return m21fp_kvMk(k, val, tick, l, r)
}

func m21fp_kvLookup(t *m21fp_kvNode, k int) (int, int, bool) {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.val, t.tick, true
		}
	}
	return 0, 0, false
}

func m21fp_kvInsert(t *m21fp_kvNode, k, val, tick int) *m21fp_kvNode {
	if t == nil {
		return m21fp_kvMk(k, val, tick, nil, nil)
	}
	if k < t.k {
		return m21fp_kvBal(t.k, t.val, t.tick, m21fp_kvInsert(t.l, k, val, tick), t.r)
	}
	if k > t.k {
		return m21fp_kvBal(t.k, t.val, t.tick, t.l, m21fp_kvInsert(t.r, k, val, tick))
	}
	return m21fp_kvMk(k, val, tick, t.l, t.r)
}

func m21fp_kvPopMin(t *m21fp_kvNode) (int, int, int, *m21fp_kvNode) {
	if t.l == nil {
		return t.k, t.val, t.tick, t.r
	}
	mk, mv, mt, nl := m21fp_kvPopMin(t.l)
	return mk, mv, mt, m21fp_kvBal(t.k, t.val, t.tick, nl, t.r)
}

func m21fp_kvDelete(t *m21fp_kvNode, k int) *m21fp_kvNode {
	if t == nil {
		return nil
	}
	if k < t.k {
		return m21fp_kvBal(t.k, t.val, t.tick, m21fp_kvDelete(t.l, k), t.r)
	}
	if k > t.k {
		return m21fp_kvBal(t.k, t.val, t.tick, t.l, m21fp_kvDelete(t.r, k))
	}
	if t.l == nil {
		return t.r
	}
	if t.r == nil {
		return t.l
	}
	mk, mv, mt, nr := m21fp_kvPopMin(t.r)
	return m21fp_kvBal(mk, mv, mt, t.l, nr)
}

func m21fp_tkH(t *m21fp_tkNode) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m21fp_tkMk(tick, key int, l, r *m21fp_tkNode) *m21fp_tkNode {
	hl, hr := m21fp_tkH(l), m21fp_tkH(r)
	if hr > hl {
		hl = hr
	}
	return &m21fp_tkNode{tick, key, hl + 1, l, r}
}

func m21fp_tkRotR(n *m21fp_tkNode) *m21fp_tkNode {
	l := n.l
	return m21fp_tkMk(l.tick, l.key, l.l, m21fp_tkMk(n.tick, n.key, l.r, n.r))
}

func m21fp_tkRotL(n *m21fp_tkNode) *m21fp_tkNode {
	r := n.r
	return m21fp_tkMk(r.tick, r.key, m21fp_tkMk(n.tick, n.key, n.l, r.l), r.r)
}

func m21fp_tkBal(tick, key int, l, r *m21fp_tkNode) *m21fp_tkNode {
	d := m21fp_tkH(l) - m21fp_tkH(r)
	if d > 1 {
		if m21fp_tkH(l.l) >= m21fp_tkH(l.r) {
			return m21fp_tkRotR(m21fp_tkMk(tick, key, l, r))
		}
		return m21fp_tkRotR(m21fp_tkMk(tick, key, m21fp_tkRotL(l), r))
	}
	if d < -1 {
		if m21fp_tkH(r.r) >= m21fp_tkH(r.l) {
			return m21fp_tkRotL(m21fp_tkMk(tick, key, l, r))
		}
		return m21fp_tkRotL(m21fp_tkMk(tick, key, l, m21fp_tkRotR(r)))
	}
	return m21fp_tkMk(tick, key, l, r)
}

func m21fp_tkInsert(t *m21fp_tkNode, tick, key int) *m21fp_tkNode {
	if t == nil {
		return m21fp_tkMk(tick, key, nil, nil)
	}
	if tick < t.tick {
		return m21fp_tkBal(t.tick, t.key, m21fp_tkInsert(t.l, tick, key), t.r)
	}
	if tick > t.tick {
		return m21fp_tkBal(t.tick, t.key, t.l, m21fp_tkInsert(t.r, tick, key))
	}
	return m21fp_tkMk(tick, key, t.l, t.r)
}

func m21fp_tkFindMin(t *m21fp_tkNode) (int, int, bool) {
	if t == nil {
		return 0, 0, false
	}
	for t.l != nil {
		t = t.l
	}
	return t.tick, t.key, true
}

func m21fp_tkPopMin(t *m21fp_tkNode) (int, int, *m21fp_tkNode) {
	if t.l == nil {
		return t.tick, t.key, t.r
	}
	mt, mk, nl := m21fp_tkPopMin(t.l)
	return mt, mk, m21fp_tkBal(t.tick, t.key, nl, t.r)
}

func m21fp_tkDelete(t *m21fp_tkNode, tick int) *m21fp_tkNode {
	if t == nil {
		return nil
	}
	if tick < t.tick {
		return m21fp_tkBal(t.tick, t.key, m21fp_tkDelete(t.l, tick), t.r)
	}
	if tick > t.tick {
		return m21fp_tkBal(t.tick, t.key, t.l, m21fp_tkDelete(t.r, tick))
	}
	if t.l == nil {
		return t.r
	}
	if t.r == nil {
		return t.l
	}
	mt, mk, nr := m21fp_tkPopMin(t.r)
	return m21fp_tkBal(mt, mk, t.l, nr)
}

func m21fp_lruGet(k int, st m21fp_state) m21fp_state {
	val, oldTick, ok := m21fp_kvLookup(st.byKey, k)
	if !ok {
		st.acc = m21fp_mod(st.acc*3+1, 1000003)
		return st
	}
	t := st.tick + 1
	byTick := m21fp_tkInsert(m21fp_tkDelete(st.byTick, oldTick), t, k)
	byKey := m21fp_kvInsert(st.byKey, k, val, t)
	return m21fp_state{
		cap:    st.cap,
		tick:   t,
		byKey:  byKey,
		byTick: byTick,
		acc:    m21fp_mod(st.acc*3+val, 1000003),
	}
}

func m21fp_lruPut(k, val int, st m21fp_state) m21fp_state {
	t := st.tick + 1
	_, oldTick, ok := m21fp_kvLookup(st.byKey, k)
	if ok {
		byTick := m21fp_tkInsert(m21fp_tkDelete(st.byTick, oldTick), t, k)
		byKey := m21fp_kvInsert(st.byKey, k, val, t)
		return m21fp_state{
			cap:    st.cap,
			tick:   t,
			byKey:  byKey,
			byTick: byTick,
			acc:    st.acc,
		}
	}
	byKey1, byTick1 := st.byKey, st.byTick
	if m21fp_kvSz(st.byKey) >= st.cap {
		if oldestTick, oldestKey, hasMin := m21fp_tkFindMin(st.byTick); hasMin {
			byKey1 = m21fp_kvDelete(st.byKey, oldestKey)
			byTick1 = m21fp_tkDelete(st.byTick, oldestTick)
		}
	}
	return m21fp_state{
		cap:    st.cap,
		tick:   t,
		byKey:  m21fp_kvInsert(byKey1, k, val, t),
		byTick: m21fp_tkInsert(byTick1, t, k),
		acc:    st.acc,
	}
}

func m21fp_stepOp(st m21fp_state, op m21fp_op) m21fp_state {
	if op.isPut {
		return m21fp_lruPut(op.k, op.v, st)
	}
	return m21fp_lruGet(op.k, st)
}

func m21fp_foldOps(ops []m21fp_op, init m21fp_state) m21fp_state {
	st := init
	for _, op := range ops {
		st = m21fp_stepOp(st, op)
	}
	return st
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ops := make([]m21fp_op, n)
		for i := 0; i < n; i++ {
			k := m21fp_mod(i*37+13, 192)
			if i%3 == 0 {
				ops[i] = m21fp_op{isPut: true, k: k, v: m21fp_mod(i*11+5, 997)}
			} else {
				ops[i] = m21fp_op{isPut: false, k: k}
			}
		}
		return func(count int) int {
			init := m21fp_state{cap: 128}
			final := m21fp_foldOps(ops[:count], init)
			return final.acc
		}
	}
}
