// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_CacheLfu2000FFI

type m22fp_op struct {
	isPut bool
	k, v  int
}

type m22fp_entry struct {
	val, freq, tick int
}

type m22fp_rankKey struct {
	freq, tick int
}

type m22fp_keyNode struct {
	k     int
	entry m22fp_entry
	h, sz int
	l, r  *m22fp_keyNode
}

type m22fp_rankNode struct {
	rk     m22fp_rankKey
	key, h int
	l, r   *m22fp_rankNode
}

type m22fp_state struct {
	cap, tick, acc int
	byKey          *m22fp_keyNode
	byRank         *m22fp_rankNode
}

func m22fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m22fp_rkCmp(a, b m22fp_rankKey) int {
	if a.freq < b.freq {
		return -1
	}
	if a.freq > b.freq {
		return 1
	}
	if a.tick < b.tick {
		return -1
	}
	if a.tick > b.tick {
		return 1
	}
	return 0
}

func m22fp_knH(t *m22fp_keyNode) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m22fp_knSz(t *m22fp_keyNode) int {
	if t == nil {
		return 0
	}
	return t.sz
}

func m22fp_knMk(k int, e m22fp_entry, l, r *m22fp_keyNode) *m22fp_keyNode {
	hl, hr := m22fp_knH(l), m22fp_knH(r)
	if hr > hl {
		hl = hr
	}
	return &m22fp_keyNode{k, e, hl + 1, m22fp_knSz(l) + 1 + m22fp_knSz(r), l, r}
}

func m22fp_knRotR(n *m22fp_keyNode) *m22fp_keyNode {
	l := n.l
	return m22fp_knMk(l.k, l.entry, l.l, m22fp_knMk(n.k, n.entry, l.r, n.r))
}

func m22fp_knRotL(n *m22fp_keyNode) *m22fp_keyNode {
	r := n.r
	return m22fp_knMk(r.k, r.entry, m22fp_knMk(n.k, n.entry, n.l, r.l), r.r)
}

func m22fp_knBal(k int, e m22fp_entry, l, r *m22fp_keyNode) *m22fp_keyNode {
	d := m22fp_knH(l) - m22fp_knH(r)
	if d > 1 {
		if m22fp_knH(l.l) >= m22fp_knH(l.r) {
			return m22fp_knRotR(m22fp_knMk(k, e, l, r))
		}
		return m22fp_knRotR(m22fp_knMk(k, e, m22fp_knRotL(l), r))
	}
	if d < -1 {
		if m22fp_knH(r.r) >= m22fp_knH(r.l) {
			return m22fp_knRotL(m22fp_knMk(k, e, l, r))
		}
		return m22fp_knRotL(m22fp_knMk(k, e, l, m22fp_knRotR(r)))
	}
	return m22fp_knMk(k, e, l, r)
}

func m22fp_knLookup(t *m22fp_keyNode, k int) (m22fp_entry, bool) {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.entry, true
		}
	}
	return m22fp_entry{}, false
}

func m22fp_knInsert(t *m22fp_keyNode, k int, e m22fp_entry) *m22fp_keyNode {
	if t == nil {
		return m22fp_knMk(k, e, nil, nil)
	}
	if k < t.k {
		return m22fp_knBal(t.k, t.entry, m22fp_knInsert(t.l, k, e), t.r)
	}
	if k > t.k {
		return m22fp_knBal(t.k, t.entry, t.l, m22fp_knInsert(t.r, k, e))
	}
	return m22fp_knMk(k, e, t.l, t.r)
}

func m22fp_knPopMin(t *m22fp_keyNode) (int, m22fp_entry, *m22fp_keyNode) {
	if t.l == nil {
		return t.k, t.entry, t.r
	}
	mk, me, nl := m22fp_knPopMin(t.l)
	return mk, me, m22fp_knBal(t.k, t.entry, nl, t.r)
}

func m22fp_knDelete(t *m22fp_keyNode, k int) *m22fp_keyNode {
	if t == nil {
		return nil
	}
	if k < t.k {
		return m22fp_knBal(t.k, t.entry, m22fp_knDelete(t.l, k), t.r)
	}
	if k > t.k {
		return m22fp_knBal(t.k, t.entry, t.l, m22fp_knDelete(t.r, k))
	}
	if t.l == nil {
		return t.r
	}
	if t.r == nil {
		return t.l
	}
	mk, me, nr := m22fp_knPopMin(t.r)
	return m22fp_knBal(mk, me, t.l, nr)
}

func m22fp_rnH(t *m22fp_rankNode) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m22fp_rnMk(rk m22fp_rankKey, key int, l, r *m22fp_rankNode) *m22fp_rankNode {
	hl, hr := m22fp_rnH(l), m22fp_rnH(r)
	if hr > hl {
		hl = hr
	}
	return &m22fp_rankNode{rk, key, hl + 1, l, r}
}

func m22fp_rnRotR(n *m22fp_rankNode) *m22fp_rankNode {
	l := n.l
	return m22fp_rnMk(l.rk, l.key, l.l, m22fp_rnMk(n.rk, n.key, l.r, n.r))
}

func m22fp_rnRotL(n *m22fp_rankNode) *m22fp_rankNode {
	r := n.r
	return m22fp_rnMk(r.rk, r.key, m22fp_rnMk(n.rk, n.key, n.l, r.l), r.r)
}

func m22fp_rnBal(rk m22fp_rankKey, key int, l, r *m22fp_rankNode) *m22fp_rankNode {
	d := m22fp_rnH(l) - m22fp_rnH(r)
	if d > 1 {
		if m22fp_rnH(l.l) >= m22fp_rnH(l.r) {
			return m22fp_rnRotR(m22fp_rnMk(rk, key, l, r))
		}
		return m22fp_rnRotR(m22fp_rnMk(rk, key, m22fp_rnRotL(l), r))
	}
	if d < -1 {
		if m22fp_rnH(r.r) >= m22fp_rnH(r.l) {
			return m22fp_rnRotL(m22fp_rnMk(rk, key, l, r))
		}
		return m22fp_rnRotL(m22fp_rnMk(rk, key, l, m22fp_rnRotR(r)))
	}
	return m22fp_rnMk(rk, key, l, r)
}

func m22fp_rnInsert(t *m22fp_rankNode, rk m22fp_rankKey, key int) *m22fp_rankNode {
	if t == nil {
		return m22fp_rnMk(rk, key, nil, nil)
	}
	c := m22fp_rkCmp(rk, t.rk)
	if c < 0 {
		return m22fp_rnBal(t.rk, t.key, m22fp_rnInsert(t.l, rk, key), t.r)
	}
	if c > 0 {
		return m22fp_rnBal(t.rk, t.key, t.l, m22fp_rnInsert(t.r, rk, key))
	}
	return m22fp_rnMk(rk, key, t.l, t.r)
}

func m22fp_rnFindMin(t *m22fp_rankNode) (m22fp_rankKey, int, bool) {
	if t == nil {
		return m22fp_rankKey{}, 0, false
	}
	for t.l != nil {
		t = t.l
	}
	return t.rk, t.key, true
}

func m22fp_rnPopMin(t *m22fp_rankNode) (m22fp_rankKey, int, *m22fp_rankNode) {
	if t.l == nil {
		return t.rk, t.key, t.r
	}
	mrk, mk, nl := m22fp_rnPopMin(t.l)
	return mrk, mk, m22fp_rnBal(t.rk, t.key, nl, t.r)
}

func m22fp_rnDelete(t *m22fp_rankNode, rk m22fp_rankKey) *m22fp_rankNode {
	if t == nil {
		return nil
	}
	c := m22fp_rkCmp(rk, t.rk)
	if c < 0 {
		return m22fp_rnBal(t.rk, t.key, m22fp_rnDelete(t.l, rk), t.r)
	}
	if c > 0 {
		return m22fp_rnBal(t.rk, t.key, t.l, m22fp_rnDelete(t.r, rk))
	}
	if t.l == nil {
		return t.r
	}
	if t.r == nil {
		return t.l
	}
	mrk, mk, nr := m22fp_rnPopMin(t.r)
	return m22fp_rnBal(mrk, mk, t.l, nr)
}

func m22fp_lfuGet(k int, st m22fp_state) m22fp_state {
	e, ok := m22fp_knLookup(st.byKey, k)
	if !ok {
		st.acc = m22fp_mod(st.acc*5+1, 1000003)
		return st
	}
	t := st.tick + 1
	f := e.freq + 1
	byRank := m22fp_rnInsert(m22fp_rnDelete(st.byRank, m22fp_rankKey{e.freq, e.tick}), m22fp_rankKey{f, t}, k)
	byKey := m22fp_knInsert(st.byKey, k, m22fp_entry{val: e.val, freq: f, tick: t})
	return m22fp_state{
		cap:    st.cap,
		tick:   t,
		byKey:  byKey,
		byRank: byRank,
		acc:    m22fp_mod(st.acc*5+e.val, 1000003),
	}
}

func m22fp_lfuPut(k, val int, st m22fp_state) m22fp_state {
	t := st.tick + 1
	if e, ok := m22fp_knLookup(st.byKey, k); ok {
		f := e.freq + 1
		byRank := m22fp_rnInsert(m22fp_rnDelete(st.byRank, m22fp_rankKey{e.freq, e.tick}), m22fp_rankKey{f, t}, k)
		byKey := m22fp_knInsert(st.byKey, k, m22fp_entry{val: val, freq: f, tick: t})
		return m22fp_state{
			cap:    st.cap,
			tick:   t,
			byKey:  byKey,
			byRank: byRank,
			acc:    st.acc,
		}
	}
	byKey1, byRank1 := st.byKey, st.byRank
	if m22fp_knSz(st.byKey) >= st.cap {
		if minRank, victim, hasMin := m22fp_rnFindMin(st.byRank); hasMin {
			byKey1 = m22fp_knDelete(st.byKey, victim)
			byRank1 = m22fp_rnDelete(st.byRank, minRank)
		}
	}
	return m22fp_state{
		cap:    st.cap,
		tick:   t,
		byKey:  m22fp_knInsert(byKey1, k, m22fp_entry{val: val, freq: 1, tick: t}),
		byRank: m22fp_rnInsert(byRank1, m22fp_rankKey{1, t}, k),
		acc:    st.acc,
	}
}

func m22fp_stepOp(st m22fp_state, op m22fp_op) m22fp_state {
	if op.isPut {
		return m22fp_lfuPut(op.k, op.v, st)
	}
	return m22fp_lfuGet(op.k, st)
}

func m22fp_foldOps(ops []m22fp_op, init m22fp_state) m22fp_state {
	st := init
	for _, op := range ops {
		st = m22fp_stepOp(st, op)
	}
	return st
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ops := make([]m22fp_op, n)
		for i := 0; i < n; i++ {
			k := m22fp_mod(i*29+7, 180)
			if i%3 == 0 {
				ops[i] = m22fp_op{isPut: true, k: k, v: m22fp_mod(i*13+3, 997)}
			} else {
				ops[i] = m22fp_op{isPut: false, k: k}
			}
		}
		return func(count int) int {
			init := m22fp_state{cap: 128}
			final := m22fp_foldOps(ops[:count], init)
			return final.acc
		}
	}
}
