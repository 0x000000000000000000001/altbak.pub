// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayZipUnzip10000FFICheatcode

type azuCC_Pair struct{ fst, snd int }

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, n)
		ys := make([]int, n)
		for i := 0; i < n; i++ {
			xs[i] = i + 1
			ys[i] = ((i + 1) % 500) + 1
		}
		return func(count int) int {
			zipped := make([]azuCC_Pair, count)
			for i := 0; i < count; i++ {
				zipped[i] = azuCC_Pair{xs[i], ys[i]}
			}
			left := make([]int, count)
			right := make([]int, count)
			for i, p := range zipped {
				left[i] = p.fst
				right[i] = p.snd
			}
			total := 0
			for i := 0; i < count; i++ {
				total += (1 + (i & 1)) * (left[i] + right[i])
			}
			return total
		}
	}
}
