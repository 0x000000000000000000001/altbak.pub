// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_EnumFromTo10000FFI

func eftFFI_enumFromTo(lo, hi int) []int {
	if hi < lo {
		return nil
	}
	out := make([]int, 0, hi-lo+1)
	for x := lo; x <= hi; x++ {
		out = append(out, x)
	}
	return out
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			arr := eftFFI_enumFromTo(1, count)
			total := 0
			for i, v := range arr {
				total += (1 + i%2) * v
			}
			return total
		}
	}
}
