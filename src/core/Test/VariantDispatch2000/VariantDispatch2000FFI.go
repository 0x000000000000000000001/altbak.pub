// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_VariantDispatch2000FFI

type varfp_state struct {
	total  int
	energy int
	count  int
}

type varfp_handlers[R any] struct {
	add        func(amount, weight int) R
	mul        func(factor, offset int) R
	clamp      func(lo, hi int) R
	shift      func(k int) R
	pair       func(a, b int) R
	maybeBoost func(present bool, v int) R
}

type varfp_event interface {
	apply(varfp_state) varfp_state
	score() int
}

type varfp_add struct{ amount, weight int }
type varfp_mul struct{ factor, offset int }
type varfp_clamp struct{ lo, hi int }
type varfp_shift struct{ k int }
type varfp_pair struct{ a, b int }
type varfp_maybeBoost struct {
	present bool
	v       int
}

func (e varfp_add) apply(st varfp_state) varfp_state {
	return varfp_state{total: (st.total + e.amount*e.weight) % 1000003, energy: st.energy, count: st.count + 1}
}
func (e varfp_add) score() int { return (e.amount + e.weight*3) % 997 }

func (e varfp_mul) apply(st varfp_state) varfp_state {
	return varfp_state{total: (st.total*e.factor + e.offset) % 1000003, energy: (st.energy + e.offset) % 1009, count: st.count}
}
func (e varfp_mul) score() int { return (e.factor*13 + e.offset) % 997 }

func (e varfp_clamp) apply(st varfp_state) varfp_state {
	t := st.total
	if t < e.lo {
		t = e.lo
	} else if t > e.hi {
		t = e.hi
	}
	return varfp_state{total: t, energy: st.energy, count: st.count + 1}
}
func (e varfp_clamp) score() int { return (e.hi - e.lo + 7) % 997 }

func (e varfp_shift) apply(st varfp_state) varfp_state {
	return varfp_state{total: (st.total + e.k*7 + st.energy) % 1000003, energy: (st.energy + e.k) % 1009, count: st.count}
}
func (e varfp_shift) score() int { return (e.k*19 + 5) % 997 }

func (e varfp_pair) apply(st varfp_state) varfp_state {
	return varfp_state{total: (st.total + e.a*3 + e.b*5) % 1000003, energy: (st.energy + e.a + e.b) % 1009, count: st.count + 1}
}
func (e varfp_pair) score() int { return (e.a*7 + e.b*11) % 997 }

func (e varfp_maybeBoost) apply(st varfp_state) varfp_state {
	if e.present {
		return varfp_state{total: (st.total + e.v*11) % 1000003, energy: (st.energy + e.v) % 1009, count: st.count}
	}
	return varfp_state{total: st.total, energy: st.energy, count: st.count + 1}
}
func (e varfp_maybeBoost) score() int {
	if e.present {
		return (e.v*23 + 1) % 997
	}
	return 13
}

func varfp_mkStepEvent(i, seed int) varfp_event {
	switch i % 6 {
	case 0:
		return varfp_add{amount: (i*7+seed)%97 + 1, weight: i%5 + 1}
	case 1:
		return varfp_mul{factor: i%7 + 2, offset: (i*3 + 11) % 89}
	case 2:
		return varfp_clamp{lo: 100, hi: 500000}
	case 3:
		return varfp_shift{k: (i*11 + 3) % 43}
	case 4:
		return varfp_pair{a: (i*5 + 2) % 61, b: (seed + i) % 59}
	default:
		if i%12 == 5 {
			return varfp_maybeBoost{present: false}
		}
		return varfp_maybeBoost{present: true, v: (i*3 + 7) % 37}
	}
}

func MakeAction(_ int) func() func(int) int {
	tbl := []varfp_event{
		varfp_add{17, 3},
		varfp_mul{3, 19},
		varfp_shift{11},
		varfp_pair{23, 29},
		varfp_maybeBoost{true, 13},
		varfp_clamp{50, 400000},
		varfp_maybeBoost{false, 0},
		varfp_add{31, 2},
	}
	st0 := varfp_state{total: 42, energy: 7, count: 0}
	return func() func(int) int {
		return func(n int) int {
			st := st0
			acc := 0
			for i := 0; i < n; i++ {
				ev1 := varfp_mkStepEvent(i, st.total)
				ev2 := tbl[i&7]
				st = ev2.apply(ev1.apply(st))
				acc = (acc + ev1.score() + ev2.score()*3) % 1000003
			}
			return (acc + st.total + st.energy*3 + st.count*7) % 1000003
		}
	}
}
