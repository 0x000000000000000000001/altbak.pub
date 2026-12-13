// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_FoldStream2000FFI

type fsfp_stream[A any] func(func(A))

func fsfp_range(start, end int) fsfp_stream[int] {
	return func(yield func(int)) {
		for i := start; i < end; i++ {
			yield(i)
		}
	}
}

func fsfp_map[A, B any](s fsfp_stream[A], f func(A) B) fsfp_stream[B] {
	return func(yield func(B)) {
		s(func(a A) { yield(f(a)) })
	}
}

func fsfp_filter[A any](s fsfp_stream[A], pred func(A) bool) fsfp_stream[A] {
	return func(yield func(A)) {
		s(func(a A) {
			if pred(a) {
				yield(a)
			}
		})
	}
}

func fsfp_mapMaybe[A, B any](s fsfp_stream[A], f func(A) (B, bool)) fsfp_stream[B] {
	return func(yield func(B)) {
		s(func(a A) {
			if b, ok := f(a); ok {
				yield(b)
			}
		})
	}
}

type fsfp_fold[A, B any] struct {
	run func(fsfp_stream[A]) B
}

func fsfp_mkFold[S, A, B any](step func(S, A) S, init S, extract func(S) B) fsfp_fold[A, B] {
	return fsfp_fold[A, B]{
		run: func(s fsfp_stream[A]) B {
			st := init
			s(func(a A) { st = step(st, a) })
			return extract(st)
		},
	}
}

type fsfp_wstate struct{ idx, acc int }
type fsfp_mmstate struct {
	empty bool
	lo    int
	hi    int
}
type fsfp_allState struct {
	sum   int
	count int
	w     fsfp_wstate
	mm    fsfp_mmstate
}

func MakeAction(_ int) func() func(int) int {
	combined := fsfp_mkFold(
		func(st fsfp_allState, a int) fsfp_allState {
			mm := st.mm
			if mm.empty {
				mm = fsfp_mmstate{empty: false, lo: a, hi: a}
			} else {
				lo, hi := mm.lo, mm.hi
				if a < lo {
					lo = a
				}
				if a > hi {
					hi = a
				}
				mm = fsfp_mmstate{empty: false, lo: lo, hi: hi}
			}
			return fsfp_allState{
				sum:   (st.sum + a) % 1000003,
				count: st.count + 1,
				w:     fsfp_wstate{idx: st.w.idx + 1, acc: (st.w.acc + a*(st.w.idx%17+1)) % 1000003},
				mm:    mm,
			}
		},
		fsfp_allState{mm: fsfp_mmstate{empty: true}},
		func(st fsfp_allState) int {
			return (st.sum + st.count*17 + st.w.acc*3 + (st.mm.hi - st.mm.lo)) % 1000003
		},
	)
	return func() func(int) int {
		return func(length int) int {
			acc := 0
			for r := 0; r < 40; r++ {
				seed := acc
				s := fsfp_mapMaybe(
					fsfp_filter(
						fsfp_map(fsfp_range(0, length), func(k int) int {
							return (k*13 + seed + 7) % 1009
						}),
						func(v int) bool { return v%3 != 0 },
					),
					func(v int) (int, bool) {
						if v%7 == 0 {
							return 0, false
						}
						return (v*5 + 11) % 10007, true
					},
				)
				res := combined.run(s)
				acc = (acc + res) % 1000003
			}
			return acc
		}
	}
}
