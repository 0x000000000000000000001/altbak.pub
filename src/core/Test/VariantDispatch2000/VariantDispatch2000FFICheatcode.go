// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_VariantDispatch2000FFICheatcode

type varcc_event struct {
	tag     uint8
	a       int
	b       int
	present bool
}

type varcc_state struct {
	total  int
	energy int
	count  int
}

func varcc_apply(st *varcc_state, ev varcc_event) {
	switch ev.tag {
	case 0:
		st.total = (st.total + ev.a*ev.b) % 1000003
		st.count++
	case 1:
		st.total = (st.total*ev.a + ev.b) % 1000003
		st.energy = (st.energy + ev.b) % 1009
	case 2:
		if st.total < ev.a {
			st.total = ev.a
		} else if st.total > ev.b {
			st.total = ev.b
		}
		st.count++
	case 3:
		st.total = (st.total + ev.a*7 + st.energy) % 1000003
		st.energy = (st.energy + ev.a) % 1009
	case 4:
		st.total = (st.total + ev.a*3 + ev.b*5) % 1000003
		st.energy = (st.energy + ev.a + ev.b) % 1009
		st.count++
	case 5:
		if ev.present {
			st.total = (st.total + ev.a*11) % 1000003
			st.energy = (st.energy + ev.a) % 1009
		} else {
			st.count++
		}
	}
}

func varcc_score(ev varcc_event) int {
	switch ev.tag {
	case 0:
		return (ev.a + ev.b*3) % 997
	case 1:
		return (ev.a*13 + ev.b) % 997
	case 2:
		return (ev.b - ev.a + 7) % 997
	case 3:
		return (ev.a*19 + 5) % 997
	case 4:
		return (ev.a*7 + ev.b*11) % 997
	default:
		if ev.present {
			return (ev.a*23 + 1) % 997
		}
		return 13
	}
}

func MakeAction(_ int) func() func(int) int {
	tbl := [8]varcc_event{
		{0, 17, 3, false},
		{1, 3, 19, false},
		{3, 11, 0, false},
		{4, 23, 29, false},
		{5, 13, 0, true},
		{2, 50, 400000, false},
		{5, 0, 0, false},
		{0, 31, 2, false},
	}
	return func() func(int) int {
		return func(n int) int {
			st := varcc_state{total: 42, energy: 7, count: 0}
			acc := 0
			for i := 0; i < n; i++ {
				var ev1 varcc_event
				switch i % 6 {
				case 0:
					ev1 = varcc_event{0, (i*7+st.total)%97 + 1, i%5 + 1, false}
				case 1:
					ev1 = varcc_event{1, i%7 + 2, (i*3 + 11) % 89, false}
				case 2:
					ev1 = varcc_event{2, 100, 500000, false}
				case 3:
					ev1 = varcc_event{3, (i*11 + 3) % 43, 0, false}
				case 4:
					ev1 = varcc_event{4, (i*5 + 2) % 61, (st.total + i) % 59, false}
				default:
					if i%12 == 5 {
						ev1 = varcc_event{5, 0, 0, false}
					} else {
						ev1 = varcc_event{5, (i*3 + 7) % 37, 0, true}
					}
				}
				ev2 := tbl[i&7]
				varcc_apply(&st, ev1)
				varcc_apply(&st, ev2)
				acc = (acc + varcc_score(ev1) + varcc_score(ev2)*3) % 1000003
			}
			return (acc + st.total + st.energy*3 + st.count*7) % 1000003
		}
	}
}
