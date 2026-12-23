// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_MapOrderedOps1000FFICheatcode

type mooCC_Node struct {
	k, v int
	h    int8
	l, r *mooCC_Node
}

func mooCC_ht(t *mooCC_Node) int8 {
	if t == nil {
		return 0
	}
	return t.h
}

func mooCC_upd(t *mooCC_Node) {
	hl, hr := mooCC_ht(t.l), mooCC_ht(t.r)
	if hr > hl {
		hl = hr
	}
	t.h = hl + 1
}

func mooCC_rotR(y *mooCC_Node) *mooCC_Node {
	x := y.l
	y.l = x.r
	x.r = y
	mooCC_upd(y)
	mooCC_upd(x)
	return x
}

func mooCC_rotL(x *mooCC_Node) *mooCC_Node {
	y := x.r
	x.r = y.l
	y.l = x
	mooCC_upd(x)
	mooCC_upd(y)
	return y
}

func mooCC_bal(t *mooCC_Node) *mooCC_Node {
	mooCC_upd(t)
	d := mooCC_ht(t.l) - mooCC_ht(t.r)
	if d > 1 {
		if mooCC_ht(t.l.l) < mooCC_ht(t.l.r) {
			t.l = mooCC_rotL(t.l)
		}
		return mooCC_rotR(t)
	}
	if d < -1 {
		if mooCC_ht(t.r.r) < mooCC_ht(t.r.l) {
			t.r = mooCC_rotR(t.r)
		}
		return mooCC_rotL(t)
	}
	return t
}

func mooCC_ins(t *mooCC_Node, k, v int, pool []mooCC_Node, next *int) *mooCC_Node {
	if t == nil {
		nd := &pool[*next]
		*next++
		*nd = mooCC_Node{k: k, v: v, h: 1}
		return nd
	}
	if k < t.k {
		t.l = mooCC_ins(t.l, k, v, pool, next)
	} else if k > t.k {
		t.r = mooCC_ins(t.r, k, v, pool, next)
	} else {
		t.v = v
		return t
	}
	return mooCC_bal(t)
}

func mooCC_popMin(t *mooCC_Node) (*mooCC_Node, *mooCC_Node) {
	if t.l == nil {
		return t, t.r
	}
	mn, nl := mooCC_popMin(t.l)
	t.l = nl
	return mn, mooCC_bal(t)
}

func mooCC_del(t *mooCC_Node, k int) *mooCC_Node {
	if t == nil {
		return nil
	}
	if k < t.k {
		t.l = mooCC_del(t.l, k)
	} else if k > t.k {
		t.r = mooCC_del(t.r, k)
	} else {
		if t.l == nil {
			return t.r
		}
		if t.r == nil {
			return t.l
		}
		mn, nr := mooCC_popMin(t.r)
		mn.l = t.l
		mn.r = nr
		return mooCC_bal(mn)
	}
	return mooCC_bal(t)
}

func mooCC_sumSize(t *mooCC_Node) (int, int) {
	if t == nil {
		return 0, 0
	}
	ls, lc := mooCC_sumSize(t.l)
	rs, rc := mooCC_sumSize(t.r)
	return ls + t.v + rs, lc + 1 + rc
}

func mooCC_key(i int) int { return (i*7919 + 104729) % 100003 }

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		keys := make([]int, n)
		vals := make([]int, n)
		queries := make([]int, n)
		deletes := make([]int, n/4)
		for i := 0; i < n; i++ {
			keys[i] = mooCC_key(i)
			vals[i] = i + 1
			if i%2 == 0 {
				queries[i] = mooCC_key(i)
			} else {
				queries[i] = mooCC_key(i + n)
			}
		}
		for i := 0; i < n/4; i++ {
			deletes[i] = mooCC_key(i * 4)
		}
		return func(_ int) int {
			pool := make([]mooCC_Node, n)
			next := 0
			var root *mooCC_Node
			for i := 0; i < n; i++ {
				root = mooCC_ins(root, keys[i], vals[i], pool, &next)
			}
			lsum := 0
			for _, k := range queries {
				cur := root
				for cur != nil {
					if k < cur.k {
						cur = cur.l
					} else if k > cur.k {
						cur = cur.r
					} else {
						lsum += cur.v
						break
					}
				}
			}
			for _, k := range deletes {
				root = mooCC_del(root, k)
			}
			rsum, sz := mooCC_sumSize(root)
			return lsum + rsum + sz
		}
	}
}
