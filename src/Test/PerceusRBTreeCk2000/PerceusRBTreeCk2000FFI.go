// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusRBTreeCk2000FFI

type m01fp_color uint8

const (
	m01fp_red   m01fp_color = 0
	m01fp_black m01fp_color = 1
)

type m01fp_tree struct {
	color m01fp_color
	left  *m01fp_tree
	key   int
	val   int
	right *m01fp_tree
}

type m01fp_list struct {
	head *m01fp_tree
	tail *m01fp_list
}

func m01fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m01fp_isRed(t *m01fp_tree) bool {
	return t != nil && t.color == m01fp_red
}

func m01fp_balance1(kv, vv int, t, x *m01fp_tree) *m01fp_tree {
	if x == nil {
		return nil
	}
	if x.left != nil && x.left.color == m01fp_red {
		ll := x.left
		return &m01fp_tree{
			color: m01fp_red,
			left:  &m01fp_tree{color: m01fp_black, left: ll.left, key: ll.key, val: ll.val, right: ll.right},
			key:   x.key,
			val:   x.val,
			right: &m01fp_tree{color: m01fp_black, left: x.right, key: kv, val: vv, right: t},
		}
	}
	if x.right != nil && x.right.color == m01fp_red {
		lr := x.right
		return &m01fp_tree{
			color: m01fp_red,
			left:  &m01fp_tree{color: m01fp_black, left: x.left, key: x.key, val: x.val, right: lr.left},
			key:   lr.key,
			val:   lr.val,
			right: &m01fp_tree{color: m01fp_black, left: lr.right, key: kv, val: vv, right: t},
		}
	}
	return &m01fp_tree{
		color: m01fp_black,
		left:  &m01fp_tree{color: m01fp_red, left: x.left, key: x.key, val: x.val, right: x.right},
		key:   kv,
		val:   vv,
		right: t,
	}
}

func m01fp_balance2(t *m01fp_tree, kv, vv int, x *m01fp_tree) *m01fp_tree {
	if x == nil {
		return nil
	}
	if x.left != nil && x.left.color == m01fp_red {
		rl := x.left
		return &m01fp_tree{
			color: m01fp_red,
			left:  &m01fp_tree{color: m01fp_black, left: t, key: kv, val: vv, right: rl.left},
			key:   rl.key,
			val:   rl.val,
			right: &m01fp_tree{color: m01fp_black, left: rl.right, key: x.key, val: x.val, right: x.right},
		}
	}
	if x.right != nil && x.right.color == m01fp_red {
		rr := x.right
		return &m01fp_tree{
			color: m01fp_red,
			left:  &m01fp_tree{color: m01fp_black, left: t, key: kv, val: vv, right: x.left},
			key:   x.key,
			val:   x.val,
			right: &m01fp_tree{color: m01fp_black, left: rr.left, key: rr.key, val: rr.val, right: rr.right},
		}
	}
	return &m01fp_tree{
		color: m01fp_black,
		left:  t,
		key:   kv,
		val:   vv,
		right: &m01fp_tree{color: m01fp_red, left: x.left, key: x.key, val: x.val, right: x.right},
	}
}

func m01fp_ins(t *m01fp_tree, kx, vx int) *m01fp_tree {
	if t == nil {
		return &m01fp_tree{color: m01fp_red, key: kx, val: vx}
	}
	if t.color == m01fp_red {
		if kx < t.key {
			return &m01fp_tree{color: m01fp_red, left: m01fp_ins(t.left, kx, vx), key: t.key, val: t.val, right: t.right}
		}
		if t.key < kx {
			return &m01fp_tree{color: m01fp_red, left: t.left, key: t.key, val: t.val, right: m01fp_ins(t.right, kx, vx)}
		}
		return &m01fp_tree{color: m01fp_red, left: t.left, key: kx, val: vx, right: t.right}
	}
	if kx < t.key {
		if m01fp_isRed(t.left) {
			return m01fp_balance1(t.key, t.val, t.right, m01fp_ins(t.left, kx, vx))
		}
		return &m01fp_tree{color: m01fp_black, left: m01fp_ins(t.left, kx, vx), key: t.key, val: t.val, right: t.right}
	}
	if t.key < kx {
		if m01fp_isRed(t.right) {
			return m01fp_balance2(t.left, t.key, t.val, m01fp_ins(t.right, kx, vx))
		}
		return &m01fp_tree{color: m01fp_black, left: t.left, key: t.key, val: t.val, right: m01fp_ins(t.right, kx, vx)}
	}
	return &m01fp_tree{color: m01fp_black, left: t.left, key: kx, val: vx, right: t.right}
}

func m01fp_setBlack(t *m01fp_tree) *m01fp_tree {
	if t == nil {
		return nil
	}
	return &m01fp_tree{color: m01fp_black, left: t.left, key: t.key, val: t.val, right: t.right}
}

func m01fp_insert(t *m01fp_tree, k, v int) *m01fp_tree {
	if m01fp_isRed(t) {
		return m01fp_setBlack(m01fp_ins(t, k, v))
	}
	return m01fp_ins(t, k, v)
}

func m01fp_buildCheckpoints(i, n int, t *m01fp_tree, acc *m01fp_list) *m01fp_list {
	if i >= n {
		return &m01fp_list{head: t, tail: acc}
	}
	key := m01fp_mod(i*37+13, n)
	tNext := m01fp_insert(t, key, m01fp_mod(i*7+1, 997))
	accNext := acc
	if m01fp_mod(i, 5) == 0 {
		accNext = &m01fp_list{head: tNext, tail: acc}
	}
	return m01fp_buildCheckpoints(i+1, n, tNext, accNext)
}

func m01fp_findVal(t *m01fp_tree, k int) int {
	if t == nil {
		return 0
	}
	if k < t.key {
		return m01fp_findVal(t.left, k)
	}
	if t.key < k {
		return m01fp_findVal(t.right, k)
	}
	return t.val
}

func m01fp_lookupSum(t *m01fp_tree, i, stride, acc int) int {
	if i <= 0 {
		return acc
	}
	v := m01fp_findVal(t, m01fp_mod(i*stride, 2000))
	return m01fp_lookupSum(t, i-1, stride, m01fp_mod(acc+v, 1000003))
}

func m01fp_foldl(f func(int, *m01fp_tree) int, acc int, xs *m01fp_list) int {
	if xs == nil {
		return acc
	}
	return m01fp_foldl(f, f(acc, xs.head), xs.tail)
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(n int) int {
			snapshots := m01fp_buildCheckpoints(0, n, nil, nil)
			return m01fp_foldl(func(acc int, tr *m01fp_tree) int {
				return m01fp_mod(acc*3+m01fp_lookupSum(tr, 12, 167, 0), 1000003)
			}, 0, snapshots)
		}
	}
}
