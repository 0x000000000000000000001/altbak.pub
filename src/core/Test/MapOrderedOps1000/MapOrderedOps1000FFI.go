// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_MapOrderedOps1000FFI

type mooFFI_Node struct {
	k, v, h int
	l, r    *mooFFI_Node
}

func mooFFI_ht(t *mooFFI_Node) int {
	if t == nil {
		return 0
	}
	return t.h
}

func mooFFI_mk(k, v int, l, r *mooFFI_Node) *mooFFI_Node {
	hl, hr := mooFFI_ht(l), mooFFI_ht(r)
	if hr > hl {
		hl = hr
	}
	return &mooFFI_Node{k, v, hl + 1, l, r}
}

func mooFFI_rotR(n *mooFFI_Node) *mooFFI_Node {
	l := n.l
	return mooFFI_mk(l.k, l.v, l.l, mooFFI_mk(n.k, n.v, l.r, n.r))
}

func mooFFI_rotL(n *mooFFI_Node) *mooFFI_Node {
	r := n.r
	return mooFFI_mk(r.k, r.v, mooFFI_mk(n.k, n.v, n.l, r.l), r.r)
}

func mooFFI_bal(k, v int, l, r *mooFFI_Node) *mooFFI_Node {
	d := mooFFI_ht(l) - mooFFI_ht(r)
	if d > 1 {
		if mooFFI_ht(l.l) >= mooFFI_ht(l.r) {
			return mooFFI_rotR(mooFFI_mk(k, v, l, r))
		}
		return mooFFI_rotR(mooFFI_mk(k, v, mooFFI_rotL(l), r))
	}
	if d < -1 {
		if mooFFI_ht(r.r) >= mooFFI_ht(r.l) {
			return mooFFI_rotL(mooFFI_mk(k, v, l, r))
		}
		return mooFFI_rotL(mooFFI_mk(k, v, l, mooFFI_rotR(r)))
	}
	return mooFFI_mk(k, v, l, r)
}

func mooFFI_ins(t *mooFFI_Node, k, v int) *mooFFI_Node {
	if t == nil {
		return mooFFI_mk(k, v, nil, nil)
	}
	if k < t.k {
		return mooFFI_bal(t.k, t.v, mooFFI_ins(t.l, k, v), t.r)
	}
	if k > t.k {
		return mooFFI_bal(t.k, t.v, t.l, mooFFI_ins(t.r, k, v))
	}
	return mooFFI_mk(k, v, t.l, t.r)
}

func mooFFI_lookup(t *mooFFI_Node, k int) int {
	for t != nil {
		if k < t.k {
			t = t.l
		} else if k > t.k {
			t = t.r
		} else {
			return t.v
		}
	}
	return 0
}

func mooFFI_popMin(t *mooFFI_Node) (int, int, *mooFFI_Node) {
	if t.l == nil {
		return t.k, t.v, t.r
	}
	mk0, mv0, nl := mooFFI_popMin(t.l)
	return mk0, mv0, mooFFI_bal(t.k, t.v, nl, t.r)
}

func mooFFI_del(t *mooFFI_Node, k int) *mooFFI_Node {
	if t == nil {
		return nil
	}
	if k < t.k {
		return mooFFI_bal(t.k, t.v, mooFFI_del(t.l, k), t.r)
	}
	if k > t.k {
		return mooFFI_bal(t.k, t.v, t.l, mooFFI_del(t.r, k))
	}
	if t.l == nil {
		return t.r
	}
	if t.r == nil {
		return t.l
	}
	mk0, mv0, nr := mooFFI_popMin(t.r)
	return mooFFI_bal(mk0, mv0, t.l, nr)
}

func mooFFI_sumSize(t *mooFFI_Node) (int, int) {
	if t == nil {
		return 0, 0
	}
	ls, lc := mooFFI_sumSize(t.l)
	rs, rc := mooFFI_sumSize(t.r)
	return ls + t.v + rs, lc + 1 + rc
}

func mooFFI_key(i int) int { return (i*7919 + 104729) % 100003 }

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		type pair struct{ k, v int }
		pairs := make([]pair, n)
		queries := make([]int, n)
		deletes := make([]int, n/4)
		for i := 0; i < n; i++ {
			pairs[i] = pair{mooFFI_key(i), i + 1}
			if i%2 == 0 {
				queries[i] = mooFFI_key(i)
			} else {
				queries[i] = mooFFI_key(i + n)
			}
		}
		for i := 0; i < n/4; i++ {
			deletes[i] = mooFFI_key(i * 4)
		}
		return func(_ int) int {
			var m *mooFFI_Node
			for _, p := range pairs {
				m = mooFFI_ins(m, p.k, p.v)
			}
			lsum := 0
			for _, k := range queries {
				lsum += mooFFI_lookup(m, k)
			}
			for _, k := range deletes {
				m = mooFFI_del(m, k)
			}
			rsum, sz := mooFFI_sumSize(m)
			return lsum + rsum + sz
		}
	}
}
