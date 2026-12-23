// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PurePatternMatch10000FFI

type ppmFFI_Op interface{ isPPMFFIOp() }
type ppmFFI_Lit struct{ x int }
type ppmFFI_Neg struct{ x int }
type ppmFFI_Add struct{ a, b int }
type ppmFFI_Sub struct{ a, b int }
type ppmFFI_Mul struct{ a, b int }
type ppmFFI_Sel struct{ c, t, f int }

func (ppmFFI_Lit) isPPMFFIOp() {}
func (ppmFFI_Neg) isPPMFFIOp() {}
func (ppmFFI_Add) isPPMFFIOp() {}
func (ppmFFI_Sub) isPPMFFIOp() {}
func (ppmFFI_Mul) isPPMFFIOp() {}
func (ppmFFI_Sel) isPPMFFIOp() {}

func ppmFFI_eval(op ppmFFI_Op) int {
	switch v := op.(type) {
	case ppmFFI_Lit:
		return v.x
	case ppmFFI_Neg:
		return -v.x
	case ppmFFI_Add:
		return v.a + v.b
	case ppmFFI_Sub:
		return v.a - v.b
	case ppmFFI_Mul:
		return v.a * v.b
	case ppmFFI_Sel:
		if v.c == 0 {
			return v.t
		}
		return v.f
	}
	return 0
}

func ppmFFI_foldl[A, B any](f func(B) func(A) B, init B, xs []A) B {
	acc := init
	for _, x := range xs {
		acc = f(acc)(x)
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		ops := make([]ppmFFI_Op, n)
		for i := 0; i < n; i++ {
			switch i % 6 {
			case 0:
				ops[i] = ppmFFI_Lit{i % 97}
			case 1:
				ops[i] = ppmFFI_Neg{i % 53}
			case 2:
				ops[i] = ppmFFI_Add{i % 41, i % 29}
			case 3:
				ops[i] = ppmFFI_Sub{i % 83, i % 19}
			case 4:
				ops[i] = ppmFFI_Mul{i % 17, (i % 13) + 1}
			default:
				ops[i] = ppmFFI_Sel{i % 3, i % 61, i % 37}
			}
		}
		return func(count int) int {
			return ppmFFI_foldl(func(acc int) func(ppmFFI_Op) int {
				return func(op ppmFFI_Op) int { return acc + ppmFFI_eval(op) }
			}, 0, ops[:count])
		}
	}
}
