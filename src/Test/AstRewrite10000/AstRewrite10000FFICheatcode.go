// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AstRewrite10000FFICheatcode

type astCC_Node struct {
	tag     uint8
	a, b, c int32
}

func astCC_build(n, seed int, nodes *[]astCC_Node) int32 {
	id := int32(len(*nodes))
	*nodes = append(*nodes, astCC_Node{})
	if n <= 1 {
		if seed%3 == 0 {
			(*nodes)[id] = astCC_Node{1, int32(seed % 31), -1, -1}
		} else {
			(*nodes)[id] = astCC_Node{0, int32(seed % 7), -1, -1}
		}
		return id
	}
	if n == 2 {
		(*nodes)[id] = astCC_Node{2, astCC_build(1, (seed+1)%100003, nodes), -1, -1}
		return id
	}
	switch seed % 4 {
	case 0:
		l := (n - 1) / 2
		(*nodes)[id] = astCC_Node{3, astCC_build(l, (seed*3+1)%100003, nodes), astCC_build(n-1-l, (seed*5+2)%100003, nodes), -1}
	case 1:
		l := (n - 1) / 2
		(*nodes)[id] = astCC_Node{4, astCC_build(l, (seed*7+3)%100003, nodes), astCC_build(n-1-l, (seed*11+4)%100003, nodes), -1}
	case 2:
		(*nodes)[id] = astCC_Node{2, astCC_build(n-1, (seed+13)%100003, nodes), -1, -1}
	default:
		a := (n - 1) / 3
		b := (n - 1 - a) / 2
		(*nodes)[id] = astCC_Node{5, astCC_build(a, (seed+1)%100003, nodes), astCC_build(b, (seed+2)%100003, nodes), astCC_build(n-1-a-b, (seed+3)%100003, nodes)}
	}
	return id
}

func astCC_rewrite(src []astCC_Node, id int32, out *[]astCC_Node) int32 {
	emit := func(tag uint8, a, b, c int32) int32 {
		nid := int32(len(*out))
		*out = append(*out, astCC_Node{tag, a, b, c})
		return nid
	}
	nd := src[id]
	switch nd.tag {
	case 0:
		return emit(0, nd.a, -1, -1)
	case 1:
		return emit(1, nd.a+1, -1, -1)
	case 2:
		r := astCC_rewrite(src, nd.a, out)
		rn := (*out)[r]
		if rn.tag == 2 {
			return rn.a
		}
		if rn.tag == 0 {
			return emit(0, (10007-rn.a)%10007, -1, -1)
		}
		return emit(2, r, -1, -1)
	case 3:
		l := astCC_rewrite(src, nd.a, out)
		r := astCC_rewrite(src, nd.b, out)
		ln, rn := (*out)[l], (*out)[r]
		if ln.tag == 0 && rn.tag == 0 {
			return emit(0, (ln.a+rn.a)%10007, -1, -1)
		}
		if rn.tag == 0 && rn.a == 0 {
			return l
		}
		if ln.tag == 0 && ln.a == 0 {
			return r
		}
		return emit(3, l, r, -1)
	case 4:
		l := astCC_rewrite(src, nd.a, out)
		r := astCC_rewrite(src, nd.b, out)
		ln, rn := (*out)[l], (*out)[r]
		if ln.tag == 0 && rn.tag == 0 {
			return emit(0, (ln.a*rn.a)%10007, -1, -1)
		}
		if (rn.tag == 0 && rn.a == 0) || (ln.tag == 0 && ln.a == 0) {
			return emit(0, 0, -1, -1)
		}
		if rn.tag == 0 && rn.a == 1 {
			return l
		}
		if ln.tag == 0 && ln.a == 1 {
			return r
		}
		return emit(4, l, r, -1)
	default:
		c := astCC_rewrite(src, nd.a, out)
		cn := (*out)[c]
		if cn.tag == 0 {
			if cn.a == 0 {
				return astCC_rewrite(src, nd.c, out)
			}
			return astCC_rewrite(src, nd.b, out)
		}
		t := astCC_rewrite(src, nd.b, out)
		f := astCC_rewrite(src, nd.c, out)
		return emit(5, c, t, f)
	}
}

func astCC_hash(nodes []astCC_Node, id int32) int {
	nd := nodes[id]
	switch nd.tag {
	case 0:
		return (int(nd.a)*3 + 1) % 1000003
	case 1:
		return (int(nd.a)*5 + 2) % 1000003
	case 2:
		return (astCC_hash(nodes, nd.a)*7 + 3) % 1000003
	case 3:
		return (astCC_hash(nodes, nd.a)*11 + astCC_hash(nodes, nd.b)*13 + 5) % 1000003
	case 4:
		return (astCC_hash(nodes, nd.a)*17 + astCC_hash(nodes, nd.b)*19 + 7) % 1000003
	default:
		return (astCC_hash(nodes, nd.a)*23 + astCC_hash(nodes, nd.b)*29 + astCC_hash(nodes, nd.c)*31 + 11) % 1000003
	}
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		src := make([]astCC_Node, 0, n)
		root := astCC_build(n, 17, &src)
		return func(_ int) int {
			out := make([]astCC_Node, 0, len(src))
			rwRoot := astCC_rewrite(src, root, &out)
			return astCC_hash(out, rwRoot)
		}
	}
}
