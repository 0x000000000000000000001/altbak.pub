package Test_AstTraverseState2000FFI

type atsFFI_node struct {
	tag   int
	iv    int
	a, b  *atsFFI_node
	args  []*atsFFI_node
	pairs [][2]*atsFFI_node
}

func atsFFI_build(n, seed int) *atsFFI_node {
	if n <= 1 {
		if seed%2 == 0 {
			return &atsFFI_node{tag: 0, iv: seed % 19}
		}
		return &atsFFI_node{tag: 1, iv: seed % 31}
	}
	switch seed % 3 {
	case 0:
		k := n - 1
		a := k / 3
		b := (k - a) / 2
		c := k - a - b
		return &atsFFI_node{
			tag:  2,
			a:    atsFFI_build(a, (seed*3+1)%1000003),
			args: []*atsFFI_node{atsFFI_build(b, (seed*5+2)%1000003), atsFFI_build(c, (seed*7+3)%1000003)},
		}
	case 1:
		leftN := (n - 1) / 2
		rightN := n - 1 - leftN
		return &atsFFI_node{
			tag: 3,
			iv:  seed % 97,
			a:   atsFFI_build(leftN, (seed*11+5)%1000003),
			b:   atsFFI_build(rightN, (seed*13+7)%1000003),
		}
	default:
		k := n - 1
		a := k / 3
		b := (k - a) / 2
		c := k - a - b
		return &atsFFI_node{
			tag:   4,
			pairs: [][2]*atsFFI_node{{atsFFI_build(a, (seed*17+1)%1000003), atsFFI_build(b, (seed*19+2)%1000003)}},
			a:     atsFFI_build(c, (seed*23+3)%1000003),
		}
	}
}

func atsFFI_rewrite(n *atsFFI_node, st int) (*atsFFI_node, int) {
	switch n.tag {
	case 0, 1:
		return &atsFFI_node{tag: n.tag, iv: n.iv}, st
	case 2:
		fn, st := atsFFI_rewrite(n.a, st)
		args := make([]*atsFFI_node, len(n.args))
		for i, ch := range n.args {
			args[i], st = atsFFI_rewrite(ch, st)
		}
		return &atsFFI_node{tag: 2, a: fn, args: args}, st
	case 3:
		rhs, st := atsFFI_rewrite(n.a, st)
		body, st := atsFFI_rewrite(n.b, st)
		return &atsFFI_node{tag: 3, iv: n.iv + st, a: rhs, b: body}, st + 1
	default:
		pairs := make([][2]*atsFFI_node, len(n.pairs))
		for i, p := range n.pairs {
			var c, b *atsFFI_node
			c, st = atsFFI_rewrite(p[0], st)
			b, st = atsFFI_rewrite(p[1], st)
			pairs[i] = [2]*atsFFI_node{c, b}
		}
		fb, st := atsFFI_rewrite(n.a, st)
		return &atsFFI_node{tag: 4, pairs: pairs, a: fb}, st
	}
}

func atsFFI_hash(n *atsFFI_node) int {
	switch n.tag {
	case 0:
		return (n.iv*3 + 1) % 1000003
	case 1:
		return (n.iv*5 + 2) % 1000003
	case 2:
		acc := atsFFI_hash(n.a)*7 + 3
		for _, ch := range n.args {
			acc = (acc*31 + atsFFI_hash(ch)) % 1000003
		}
		return acc
	case 3:
		return (n.iv*11 + atsFFI_hash(n.a)*13 + atsFFI_hash(n.b)*17 + 5) % 1000003
	default:
		acc := atsFFI_hash(n.a) + 7
		for _, p := range n.pairs {
			acc = (acc*29 + atsFFI_hash(p[0])*19 + atsFFI_hash(p[1])*23) % 1000003
		}
		return acc
	}
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		tree := atsFFI_build(size, 17)
		return func(_ int) int {
			out, _ := atsFFI_rewrite(tree, 1)
			return atsFFI_hash(out)
		}
	}
}
