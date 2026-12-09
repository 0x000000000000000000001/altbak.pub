// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PerceusRBTreeCk2000FFICheatcode

type m01imp_node struct {
	color uint8
	key   int32
	val   int32
	left  int32
	right int32
}

type m01imp_arena struct {
	nodes []m01imp_node
}

func (a *m01imp_arena) alloc(color uint8, l int32, k, v int32, r int32) int32 {
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, m01imp_node{color: color, key: k, val: v, left: l, right: r})
	return id
}

func (a *m01imp_arena) isRed(t int32) bool {
	return t != 0 && a.nodes[t].color == 0
}

func (a *m01imp_arena) balance1(kv, vv int32, t, x int32) int32 {
	if x == 0 {
		return 0
	}
	xn := a.nodes[x]
	if xn.left != 0 && a.nodes[xn.left].color == 0 {
		ll := a.nodes[xn.left]
		lNew := a.alloc(1, ll.left, ll.key, ll.val, ll.right)
		rNew := a.alloc(1, xn.right, kv, vv, t)
		return a.alloc(0, lNew, xn.key, xn.val, rNew)
	}
	if xn.right != 0 && a.nodes[xn.right].color == 0 {
		lr := a.nodes[xn.right]
		lNew := a.alloc(1, xn.left, xn.key, xn.val, lr.left)
		rNew := a.alloc(1, lr.right, kv, vv, t)
		return a.alloc(0, lNew, lr.key, lr.val, rNew)
	}
	lNew := a.alloc(0, xn.left, xn.key, xn.val, xn.right)
	return a.alloc(1, lNew, kv, vv, t)
}

func (a *m01imp_arena) balance2(t, kv, vv, x int32) int32 {
	if x == 0 {
		return 0
	}
	xn := a.nodes[x]
	if xn.left != 0 && a.nodes[xn.left].color == 0 {
		rl := a.nodes[xn.left]
		lNew := a.alloc(1, t, kv, vv, rl.left)
		rNew := a.alloc(1, rl.right, xn.key, xn.val, xn.right)
		return a.alloc(0, lNew, rl.key, rl.val, rNew)
	}
	if xn.right != 0 && a.nodes[xn.right].color == 0 {
		rr := a.nodes[xn.right]
		lNew := a.alloc(1, t, kv, vv, xn.left)
		rNew := a.alloc(1, rr.left, rr.key, rr.val, rr.right)
		return a.alloc(0, lNew, xn.key, xn.val, rNew)
	}
	rNew := a.alloc(0, xn.left, xn.key, xn.val, xn.right)
	return a.alloc(1, t, kv, vv, rNew)
}

func (a *m01imp_arena) ins(t, kx, vx int32) int32 {
	if t == 0 {
		return a.alloc(0, 0, kx, vx, 0)
	}
	tn := a.nodes[t]
	if tn.color == 0 {
		if kx < tn.key {
			nl := a.ins(tn.left, kx, vx)
			return a.alloc(0, nl, tn.key, tn.val, tn.right)
		}
		if tn.key < kx {
			nr := a.ins(tn.right, kx, vx)
			return a.alloc(0, tn.left, tn.key, tn.val, nr)
		}
		return a.alloc(0, tn.left, kx, vx, tn.right)
	}
	if kx < tn.key {
		if a.isRed(tn.left) {
			nl := a.ins(tn.left, kx, vx)
			return a.balance1(tn.key, tn.val, tn.right, nl)
		}
		nl := a.ins(tn.left, kx, vx)
		return a.alloc(1, nl, tn.key, tn.val, tn.right)
	}
	if tn.key < kx {
		if a.isRed(tn.right) {
			nr := a.ins(tn.right, kx, vx)
			return a.balance2(tn.left, tn.key, tn.val, nr)
		}
		nr := a.ins(tn.right, kx, vx)
		return a.alloc(1, tn.left, tn.key, tn.val, nr)
	}
	return a.alloc(1, tn.left, kx, vx, tn.right)
}

func (a *m01imp_arena) insert(t, k, v int32) int32 {
	wasRed := a.isRed(t)
	res := a.ins(t, k, v)
	if wasRed && res != 0 {
		rn := a.nodes[res]
		return a.alloc(1, rn.left, rn.key, rn.val, rn.right)
	}
	return res
}

func (a *m01imp_arena) find(t, k int32) int {
	nodes := a.nodes
	for t != 0 {
		tn := nodes[t]
		if k < tn.key {
			t = tn.left
		} else if tn.key < k {
			t = tn.right
		} else {
			return int(tn.val)
		}
	}
	return 0
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		poolCap := 100000
		if n*50 > poolCap {
			poolCap = n * 50
		}
		arena := m01imp_arena{nodes: make([]m01imp_node, 1, poolCap)}
		snaps := make([]int32, 0, n/5+2)
		return func(count int) int {
			arena.nodes = arena.nodes[:1]
			snaps = snaps[:0]
			var t int32
			for i := 0; i < count; i++ {
				key := int32((i*37 + 13) % count)
				val := int32((i*7 + 1) % 997)
				t = arena.insert(t, key, val)
				if i%5 == 0 {
					snaps = append(snaps, t)
				}
			}
			snaps = append(snaps, t)
			total := 0
			for s := len(snaps) - 1; s >= 0; s-- {
				tr := snaps[s]
				acc := 0
				for i := 12; i > 0; i-- {
					acc = (acc + arena.find(tr, int32((i*167)%2000))) % 1000003
				}
				total = (total*3 + acc) % 1000003
			}
			return total
		}
	}
}
