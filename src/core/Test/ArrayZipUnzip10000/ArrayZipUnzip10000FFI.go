// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ArrayZipUnzip10000FFI

type azuFFI_Pair[A, B any] struct{ fst A; snd B }

func azuFFI_zip[A, B any](xs []A, ys []B) []azuFFI_Pair[A, B] {
	n := len(xs)
	if len(ys) < n {
		n = len(ys)
	}
	out := make([]azuFFI_Pair[A, B], n)
	for i := 0; i < n; i++ {
		out[i] = azuFFI_Pair[A, B]{xs[i], ys[i]}
	}
	return out
}

func azuFFI_unzip[A, B any](ps []azuFFI_Pair[A, B]) ([]A, []B) {
	l := make([]A, len(ps))
	r := make([]B, len(ps))
	for i, p := range ps {
		l[i] = p.fst
		r[i] = p.snd
	}
	return l, r
}

func azuFFI_checksum(xs []int) int {
	total := 0
	for i, v := range xs {
		total += (1 + i%2) * v
	}
	return total
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		xs := make([]int, n)
		ys := make([]int, n)
		for i := 0; i < n; i++ {
			xs[i] = i + 1
			ys[i] = ((i + 1) % 500) + 1
		}
		return func(count int) int {
			l, r := azuFFI_unzip(azuFFI_zip(xs[:count], ys[:count]))
			return azuFFI_checksum(l) + azuFFI_checksum(r)
		}
	}
}
