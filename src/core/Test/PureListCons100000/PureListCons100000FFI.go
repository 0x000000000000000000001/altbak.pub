// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PureListCons100000FFI

type plcFFI_Node struct {
	head int
	tail *plcFFI_Node
}

func plcFFI_build(n int, acc *plcFFI_Node) *plcFFI_Node {
	for n > 0 {
		acc = &plcFFI_Node{head: (n % 1000) + 1, tail: acc}
		n--
	}
	return acc
}

func plcFFI_fold(f func(int) func(int) func(int) int, init int, node *plcFFI_Node) int {
	acc := init
	idx := 0
	for node != nil {
		acc = f(idx)(acc)(node.head)
		node = node.tail
		idx++
	}
	return acc
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			list := plcFFI_build(count, nil)
			return plcFFI_fold(func(idx int) func(int) func(int) int {
				return func(total int) func(int) int {
					return func(x int) int { return total + (1+(idx%2))*x }
				}
			}, 0, list)
		}
	}
}
