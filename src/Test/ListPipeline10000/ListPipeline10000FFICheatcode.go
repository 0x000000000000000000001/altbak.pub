// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ListPipeline10000FFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			m := count / 2
			arr := make([]int, m)
			for i := 0; i < m; i++ {
				arr[i] = ((i+1)*6 + 1) % 1000003
			}
			acc := 0
			for i := 0; i < m; i++ {
				acc = (acc + (arr[i]+arr[m-1-i])%1000003) % 1000003
			}
			return acc
		}
	}
}
