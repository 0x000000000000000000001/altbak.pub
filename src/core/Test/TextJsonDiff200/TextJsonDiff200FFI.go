// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TextJsonDiff200FFI

type m32fp_JVal interface{ m32fp_isJVal() }
type m32fp_JNull struct{}
type m32fp_JBool struct{ b bool }
type m32fp_JInt struct{ n int }
type m32fp_JStr struct{ s string }
type m32fp_JArr struct{ xs []m32fp_JVal }
type m32fp_JObj struct{ m *m32fp_Node }

func (*m32fp_JNull) m32fp_isJVal() {}
func (*m32fp_JBool) m32fp_isJVal() {}
func (*m32fp_JInt) m32fp_isJVal()  {}
func (*m32fp_JStr) m32fp_isJVal()  {}
func (*m32fp_JArr) m32fp_isJVal()  {}
func (*m32fp_JObj) m32fp_isJVal()  {}

type m32fp_Node struct {
	k string
	v m32fp_JVal
	h int
	l *m32fp_Node
	r *m32fp_Node
}

type m32fp_KV struct {
	k string
	v m32fp_JVal
}

func m32fp_ht(t *m32fp_Node) int {
	if t == nil {
		return 0
	}
	return t.h
}

func m32fp_mk(k string, v m32fp_JVal, l, r *m32fp_Node) *m32fp_Node {
	hl, hr := m32fp_ht(l), m32fp_ht(r)
	if hr > hl {
		hl = hr
	}
	return &m32fp_Node{k, v, hl + 1, l, r}
}

func m32fp_rotR(n *m32fp_Node) *m32fp_Node {
	l := n.l
	return m32fp_mk(l.k, l.v, l.l, m32fp_mk(n.k, n.v, l.r, n.r))
}

func m32fp_rotL(n *m32fp_Node) *m32fp_Node {
	r := n.r
	return m32fp_mk(r.k, r.v, m32fp_mk(n.k, n.v, n.l, r.l), r.r)
}

func m32fp_bal(k string, v m32fp_JVal, l, r *m32fp_Node) *m32fp_Node {
	d := m32fp_ht(l) - m32fp_ht(r)
	if d > 1 {
		if m32fp_ht(l.l) >= m32fp_ht(l.r) {
			return m32fp_rotR(m32fp_mk(k, v, l, r))
		}
		return m32fp_rotR(m32fp_mk(k, v, m32fp_rotL(l), r))
	}
	if d < -1 {
		if m32fp_ht(r.r) >= m32fp_ht(r.l) {
			return m32fp_rotL(m32fp_mk(k, v, l, r))
		}
		return m32fp_rotL(m32fp_mk(k, v, l, m32fp_rotR(r)))
	}
	return m32fp_mk(k, v, l, r)
}

func m32fp_ins(t *m32fp_Node, k string, v m32fp_JVal) *m32fp_Node {
	if t == nil {
		return m32fp_mk(k, v, nil, nil)
	}
	if k < t.k {
		return m32fp_bal(t.k, t.v, m32fp_ins(t.l, k, v), t.r)
	}
	if k > t.k {
		return m32fp_bal(t.k, t.v, t.l, m32fp_ins(t.r, k, v))
	}
	return m32fp_mk(k, v, t.l, t.r)
}

func m32fp_lookup(t *m32fp_Node, k string) (m32fp_JVal, bool) {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.v, true
		}
	}
	return nil, false
}

func m32fp_toSlice(t *m32fp_Node, dst []m32fp_KV) []m32fp_KV {
	if t == nil {
		return dst
	}
	dst = m32fp_toSlice(t.l, dst)
	dst = append(dst, m32fp_KV{t.k, t.v})
	return m32fp_toSlice(t.r, dst)
}

func m32fp_eqJVal(a, b m32fp_JVal) bool {
	switch av := a.(type) {
	case *m32fp_JNull:
		_, ok := b.(*m32fp_JNull)
		return ok
	case *m32fp_JBool:
		bv, ok := b.(*m32fp_JBool)
		return ok && av.b == bv.b
	case *m32fp_JInt:
		bv, ok := b.(*m32fp_JInt)
		return ok && av.n == bv.n
	case *m32fp_JStr:
		bv, ok := b.(*m32fp_JStr)
		return ok && av.s == bv.s
	case *m32fp_JArr:
		bv, ok := b.(*m32fp_JArr)
		if !ok || len(av.xs) != len(bv.xs) {
			return false
		}
		for i := range av.xs {
			if !m32fp_eqJVal(av.xs[i], bv.xs[i]) {
				return false
			}
		}
		return true
	case *m32fp_JObj:
		bv, ok := b.(*m32fp_JObj)
		if !ok {
			return false
		}
		sa := m32fp_toSlice(av.m, nil)
		sb := m32fp_toSlice(bv.m, nil)
		if len(sa) != len(sb) {
			return false
		}
		for i := range sa {
			if sa[i].k != sb[i].k || !m32fp_eqJVal(sa[i].v, sb[i].v) {
				return false
			}
		}
		return true
	}
	return false
}

type m32fp_Patch interface{ m32fp_isPatch() }
type m32fp_Added struct {
	k string
	v m32fp_JVal
}
type m32fp_Removed struct{ k string }
type m32fp_Changed struct {
	k string
	v m32fp_JVal
}
type m32fp_Nested struct {
	k  string
	ps []m32fp_Patch
}

func (*m32fp_Added) m32fp_isPatch()   {}
func (*m32fp_Removed) m32fp_isPatch() {}
func (*m32fp_Changed) m32fp_isPatch() {}
func (*m32fp_Nested) m32fp_isPatch()  {}

func m32fp_diffObj(a, b *m32fp_Node) []m32fp_Patch {
	var out []m32fp_Patch
	for _, kv := range m32fp_toSlice(a, nil) {
		vb, ok := m32fp_lookup(b, kv.k)
		if !ok {
			out = append(out, &m32fp_Removed{kv.k})
		} else if !m32fp_eqJVal(kv.v, vb) {
			oa, aok := kv.v.(*m32fp_JObj)
			ob, bok := vb.(*m32fp_JObj)
			if aok && bok {
				sub := m32fp_diffObj(oa.m, ob.m)
				if len(sub) > 0 {
					out = append(out, &m32fp_Nested{kv.k, sub})
				}
			} else {
				out = append(out, &m32fp_Changed{kv.k, vb})
			}
		}
	}
	for _, kv := range m32fp_toSlice(b, nil) {
		if _, ok := m32fp_lookup(a, kv.k); !ok {
			out = append(out, &m32fp_Added{kv.k, kv.v})
		}
	}
	return out
}

func m32fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m32fp_scorePatch(p m32fp_Patch) int {
	switch v := p.(type) {
	case *m32fp_Added:
		return 3
	case *m32fp_Removed:
		return 5
	case *m32fp_Changed:
		switch cv := v.v.(type) {
		case *m32fp_JInt:
			return 7 + m32fp_mod(cv.n, 19)
		case *m32fp_JBool:
			if cv.b {
				return 11
			}
			return 13
		default:
			return 17
		}
	case *m32fp_Nested:
		acc := 1
		for _, sp := range v.ps {
			acc = (acc*3 + m32fp_scorePatch(sp)) % 1000003
		}
		return acc
	}
	return 0
}

func m32fp_mkNode(variant, i int) *m32fp_Node {
	var meta *m32fp_Node
	ver := 1
	if variant == 1 && i%4 == 0 {
		ver = 2
	}
	tag := "old"
	if variant == 1 && i%6 == 0 {
		tag = "new"
	}
	meta = m32fp_ins(meta, "ver", &m32fp_JInt{ver})
	meta = m32fp_ins(meta, "tag", &m32fp_JStr{tag})

	scoreAdd := 0
	if i%5 == 0 {
		scoreAdd = 7
	}
	flagAdd := 0
	if i%9 == 0 {
		flagAdd = 1
	}
	var base *m32fp_Node
	base = m32fp_ins(base, "id", &m32fp_JInt{i})
	base = m32fp_ins(base, "score", &m32fp_JInt{(i*13 + variant*scoreAdd) % 500})
	base = m32fp_ins(base, "flag", &m32fp_JBool{(i+variant*flagAdd)%2 == 0})
	base = m32fp_ins(base, "meta", &m32fp_JObj{meta})
	if variant == 0 && i%11 == 0 {
		return m32fp_ins(base, "legacy", &m32fp_JNull{})
	}
	if variant == 1 && i%13 == 0 {
		return m32fp_ins(base, "extra", &m32fp_JInt{i + 1})
	}
	return base
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		lefts := make([]*m32fp_Node, n)
		rights := make([]*m32fp_Node, n)
		for i := 0; i < n; i++ {
			lefts[i] = m32fp_mkNode(0, i)
			rights[i] = m32fp_mkNode(1, i)
		}
		return func(count int) int {
			total := 0
			for i := 0; i < count; i++ {
				ps := m32fp_diffObj(lefts[i], rights[i])
				for _, p := range ps {
					total = (total*7 + m32fp_scorePatch(p)) % 1000003
				}
			}
			return total
		}
	}
}
