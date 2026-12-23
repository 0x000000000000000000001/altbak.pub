// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AstRewrite10000FFI

type astFFI_Expr interface{ isAstFFIExpr() }
type astFFI_Lit struct{ v int }
type astFFI_Var struct{ v int }
type astFFI_Neg struct{ e astFFI_Expr }
type astFFI_Add struct{ l, r astFFI_Expr }
type astFFI_Mul struct{ l, r astFFI_Expr }
type astFFI_If struct{ c, t, f astFFI_Expr }

func (*astFFI_Lit) isAstFFIExpr() {}
func (*astFFI_Var) isAstFFIExpr() {}
func (*astFFI_Neg) isAstFFIExpr() {}
func (*astFFI_Add) isAstFFIExpr() {}
func (*astFFI_Mul) isAstFFIExpr() {}
func (*astFFI_If) isAstFFIExpr()  {}

func astFFI_build(n, seed int) astFFI_Expr {
	if n <= 1 {
		if seed%3 == 0 {
			return &astFFI_Var{seed % 31}
		}
		return &astFFI_Lit{seed % 7}
	}
	if n == 2 {
		return &astFFI_Neg{astFFI_build(1, (seed+1)%100003)}
	}
	switch seed % 4 {
	case 0:
		l := (n - 1) / 2
		return &astFFI_Add{astFFI_build(l, (seed*3+1)%100003), astFFI_build(n-1-l, (seed*5+2)%100003)}
	case 1:
		l := (n - 1) / 2
		return &astFFI_Mul{astFFI_build(l, (seed*7+3)%100003), astFFI_build(n-1-l, (seed*11+4)%100003)}
	case 2:
		return &astFFI_Neg{astFFI_build(n-1, (seed+13)%100003)}
	default:
		a := (n - 1) / 3
		b := (n - 1 - a) / 2
		return &astFFI_If{astFFI_build(a, (seed+1)%100003), astFFI_build(b, (seed+2)%100003), astFFI_build(n-1-a-b, (seed+3)%100003)}
	}
}

func astFFI_rewrite(e astFFI_Expr) astFFI_Expr {
	switch v := e.(type) {
	case *astFFI_Lit:
		return &astFFI_Lit{v.v}
	case *astFFI_Var:
		return &astFFI_Var{v.v + 1}
	case *astFFI_Neg:
		r := astFFI_rewrite(v.e)
		switch rv := r.(type) {
		case *astFFI_Neg:
			return rv.e
		case *astFFI_Lit:
			return &astFFI_Lit{(10007 - rv.v) % 10007}
		default:
			return &astFFI_Neg{r}
		}
	case *astFFI_Add:
		l, r := astFFI_rewrite(v.l), astFFI_rewrite(v.r)
		ll, lok := l.(*astFFI_Lit)
		rl, rok := r.(*astFFI_Lit)
		if lok && rok {
			return &astFFI_Lit{(ll.v + rl.v) % 10007}
		}
		if rok && rl.v == 0 {
			return l
		}
		if lok && ll.v == 0 {
			return r
		}
		return &astFFI_Add{l, r}
	case *astFFI_Mul:
		l, r := astFFI_rewrite(v.l), astFFI_rewrite(v.r)
		ll, lok := l.(*astFFI_Lit)
		rl, rok := r.(*astFFI_Lit)
		if lok && rok {
			return &astFFI_Lit{(ll.v * rl.v) % 10007}
		}
		if (rok && rl.v == 0) || (lok && ll.v == 0) {
			return &astFFI_Lit{0}
		}
		if rok && rl.v == 1 {
			return l
		}
		if lok && ll.v == 1 {
			return r
		}
		return &astFFI_Mul{l, r}
	case *astFFI_If:
		c := astFFI_rewrite(v.c)
		if cl, ok := c.(*astFFI_Lit); ok {
			if cl.v == 0 {
				return astFFI_rewrite(v.f)
			}
			return astFFI_rewrite(v.t)
		}
		return &astFFI_If{c, astFFI_rewrite(v.t), astFFI_rewrite(v.f)}
	}
	return e
}

func astFFI_hash(e astFFI_Expr) int {
	switch v := e.(type) {
	case *astFFI_Lit:
		return (v.v*3 + 1) % 1000003
	case *astFFI_Var:
		return (v.v*5 + 2) % 1000003
	case *astFFI_Neg:
		return (astFFI_hash(v.e)*7 + 3) % 1000003
	case *astFFI_Add:
		return (astFFI_hash(v.l)*11 + astFFI_hash(v.r)*13 + 5) % 1000003
	case *astFFI_Mul:
		return (astFFI_hash(v.l)*17 + astFFI_hash(v.r)*19 + 7) % 1000003
	case *astFFI_If:
		return (astFFI_hash(v.c)*23 + astFFI_hash(v.t)*29 + astFFI_hash(v.f)*31 + 11) % 1000003
	}
	return 0
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ast := astFFI_build(n, 17)
		return func(_ int) int {
			return astFFI_hash(astFFI_rewrite(ast))
		}
	}
}
