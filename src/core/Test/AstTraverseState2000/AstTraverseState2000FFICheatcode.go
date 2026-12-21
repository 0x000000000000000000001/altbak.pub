package Test_AstTraverseState2000FFICheatcode

type atsImp_node struct {
	tag   int
	iv    int
	a, b  *atsImp_node
	args  []*atsImp_node
	pairs [][2]*atsImp_node
}

func atsImp_build(n, seed int) *atsImp_node {
	if n <= 1 {
		if seed%2 == 0 {
			return &atsImp_node{tag: 0, iv: seed % 19}
		}
		return &atsImp_node{tag: 1, iv: seed % 31}
	}
	switch seed % 3 {
	case 0:
		k := n - 1
		a := k / 3
		b := (k - a) / 2
		c := k - a - b
		return &atsImp_node{
			tag:  2,
			a:    atsImp_build(a, (seed*3+1)%1000003),
			args: []*atsImp_node{atsImp_build(b, (seed*5+2)%1000003), atsImp_build(c, (seed*7+3)%1000003)},
		}
	case 1:
		leftN := (n - 1) / 2
		rightN := n - 1 - leftN
		return &atsImp_node{
			tag: 3,
			iv:  seed % 97,
			a:   atsImp_build(leftN, (seed*11+5)%1000003),
			b:   atsImp_build(rightN, (seed*13+7)%1000003),
		}
	default:
		k := n - 1
		a := k / 3
		b := (k - a) / 2
		c := k - a - b
		return &atsImp_node{
			tag:   4,
			pairs: [][2]*atsImp_node{{atsImp_build(a, (seed*17+1)%1000003), atsImp_build(b, (seed*19+2)%1000003)}},
			a:     atsImp_build(c, (seed*23+3)%1000003),
		}
	}
}

func atsImp_rewrite(n *atsImp_node, st *int) *atsImp_node {
	switch n.tag {
	case 0, 1:
		return &atsImp_node{tag: n.tag, iv: n.iv}
	case 2:
		fn := atsImp_rewrite(n.a, st)
		args := make([]*atsImp_node, len(n.args))
		for i, ch := range n.args {
			args[i] = atsImp_rewrite(ch, st)
		}
		return &atsImp_node{tag: 2, a: fn, args: args}
	case 3:
		rhs := atsImp_rewrite(n.a, st)
		body := atsImp_rewrite(n.b, st)
		v := n.iv + *st
		*st++
		return &atsImp_node{tag: 3, iv: v, a: rhs, b: body}
	default:
		pairs := make([][2]*atsImp_node, len(n.pairs))
		for i, p := range n.pairs {
			c := atsImp_rewrite(p[0], st)
			b := atsImp_rewrite(p[1], st)
			pairs[i] = [2]*atsImp_node{c, b}
		}
		fb := atsImp_rewrite(n.a, st)
		return &atsImp_node{tag: 4, pairs: pairs, a: fb}
	}
}

func atsImp_hash(n *atsImp_node) int {
	switch n.tag {
	case 0:
		return (n.iv*3 + 1) % 1000003
	case 1:
		return (n.iv*5 + 2) % 1000003
	case 2:
		acc := atsImp_hash(n.a)*7 + 3
		for _, ch := range n.args {
			acc = (acc*31 + atsImp_hash(ch)) % 1000003
		}
		return acc
	case 3:
		return (n.iv*11 + atsImp_hash(n.a)*13 + atsImp_hash(n.b)*17 + 5) % 1000003
	default:
		acc := atsImp_hash(n.a) + 7
		for _, p := range n.pairs {
			acc = (acc*29 + atsImp_hash(p[0])*19 + atsImp_hash(p[1])*23) % 1000003
		}
		return acc
	}
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		tree := atsImp_build(size, 17)
		return func(_ int) int {
			st := 1
			return atsImp_hash(atsImp_rewrite(tree, &st))
		}
	}
}
