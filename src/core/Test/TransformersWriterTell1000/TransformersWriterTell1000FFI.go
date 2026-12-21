// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TransformersWriterTell1000FFI

type twtFFI_node struct {
	leaf bool
	v    int
	l, r *twtFFI_node
}
type twtFFI_cons struct {
	h int
	t *twtFFI_cons
}

func twtFFI_build(d, seed int) *twtFFI_node {
	if d <= 0 {
		return &twtFFI_node{leaf: true, v: (seed*17 + 3) % 997}
	}
	return &twtFFI_node{v: (seed*31 + d) % 997, l: twtFFI_build(d-1, seed*2+1), r: twtFFI_build(d-1, seed*2+2)}
}

func twtFFI_collect(n *twtFFI_node, tail *twtFFI_cons) *twtFFI_cons {
	if n.leaf {
		return &twtFFI_cons{h: n.v, t: tail}
	}
	return &twtFFI_cons{h: n.v, t: twtFFI_collect(n.l, twtFFI_collect(n.r, tail))}
}

func MakeAction(depth int) func() func(int) int {
	return func() func(int) int {
		tree := twtFFI_build(depth, 5)
		return func(_ int) int {
			xs := twtFFI_collect(tree, nil)
			acc := 0
			for xs != nil {
				acc = (acc*31 + xs.h) % 1000003
				xs = xs.t
			}
			return acc
		}
	}
}
