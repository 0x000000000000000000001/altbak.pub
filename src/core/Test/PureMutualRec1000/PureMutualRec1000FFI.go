// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_PureMutualRec1000FFI

func pmrFFI_stepA(n, acc int) int {
	if n == 0 {
		return acc
	}
	return pmrFFI_stepB(n-1, (acc+n)%1000003)
}

func pmrFFI_stepB(n, acc int) int {
	if n == 0 {
		return acc
	}
	return pmrFFI_stepC(n-1, (acc+n*2+1)%1000003)
}

func pmrFFI_stepC(n, acc int) int {
	if n == 0 {
		return acc
	}
	return pmrFFI_stepA(n-1, (acc+(n%17)+3)%1000003)
}

func pmrFFI_rounds(r, depth, total int) int {
	if r == 0 {
		return total
	}
	return pmrFFI_rounds(r-1, depth, total+pmrFFI_stepA(depth, r))
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			return pmrFFI_rounds(10, count, 0)
		}
	}
}
