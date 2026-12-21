// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_ListPipeline10000FFI

type lpFFI_cons struct {
	h int
	t *lpFFI_cons
}

func lpFFI_rev(xs *lpFFI_cons) *lpFFI_cons {
	var r *lpFFI_cons
	for xs != nil {
		r = &lpFFI_cons{h: xs.h, t: r}
		xs = xs.t
	}
	return r
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(count int) int {
			var xs *lpFFI_cons
			for k := count; k > 0; k-- {
				xs = &lpFFI_cons{h: k, t: xs}
			}
			var ev *lpFFI_cons
			for p := xs; p != nil; p = p.t {
				if p.h%2 == 0 {
					ev = &lpFFI_cons{h: p.h, t: ev}
				}
			}
			ev = lpFFI_rev(ev)
			var mp *lpFFI_cons
			for p := ev; p != nil; p = p.t {
				mp = &lpFFI_cons{h: (p.h*3 + 1) % 1000003, t: mp}
			}
			fwd := lpFFI_rev(mp)
			acc := 0
			for a, b := fwd, mp; a != nil && b != nil; a, b = a.t, b.t {
				acc = (acc + (a.h+b.h)%1000003) % 1000003
			}
			return acc
		}
	}
}
