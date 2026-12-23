// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayConcat100x100FFI

func ac100FFI_concat[A any](chunks [][]A) []A {
	total := 0
	for _, ch := range chunks {
		total += len(ch)
	}
	out := make([]A, 0, total)
	for _, ch := range chunks {
		out = append(out, ch...)
	}
	return out
}

func ac100FFI_foldl[A, B any](f func(B) func(A) B, init B, xs []A) B {
	acc := init
	for _, x := range xs {
		acc = f(acc)(x)
	}
	return acc
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		chunks := make([][]int, n)
		for i := 0; i < n; i++ {
			ch := make([]int, 100)
			for j := 0; j < 100; j++ {
				ch[j] = i*100 + j + 1
			}
			chunks[i] = ch
		}
		return func(count int) int {
			flat := ac100FFI_concat(chunks[:count])
			type accT struct{ idx, total int }
			res := ac100FFI_foldl(func(a accT) func(int) accT {
				return func(v int) accT { return accT{a.idx + 1, a.total + (1+a.idx%2)*v} }
			}, accT{}, flat)
			return res.total
		}
	}
}
