// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TransformersWriterTell1000FFICheatcode

type twtImp_node struct {
	leaf bool
	v    int
	l, r *twtImp_node
}

func twtImp_build(d, seed int) *twtImp_node {
	if d <= 0 {
		return &twtImp_node{leaf: true, v: (seed*17 + 3) % 997}
	}
	return &twtImp_node{v: (seed*31 + d) % 997, l: twtImp_build(d-1, seed*2+1), r: twtImp_build(d-1, seed*2+2)}
}

func MakeAction(depth int) func() func(int) int {
	return func() func(int) int {
		tree := twtImp_build(depth, 5)
		return func(_ int) int {
			out := make([]int, 0, 1024)
			stack := []*twtImp_node{tree}
			for len(stack) > 0 {
				n := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				out = append(out, n.v)
				if !n.leaf {
					stack = append(stack, n.r, n.l)
				}
			}
			acc := 0
			for _, v := range out {
				acc = (acc*31 + v) % 1000003
			}
			return acc
		}
	}
}
