// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PureListCons100000FFICheatcode

type plcCC_Node struct {
	head int32
	tail *plcCC_Node
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			nodes := make([]plcCC_Node, count)
			var head *plcCC_Node
			for n := count; n > 0; n-- {
				nd := &nodes[n-1]
				nd.head = int32((n % 1000) + 1)
				nd.tail = head
				head = nd
			}
			total := 0
			idx := 0
			for cur := head; cur != nil; cur = cur.tail {
				total += (1 + (idx & 1)) * int(cur.head)
				idx++
			}
			return total
		}
	}
}
