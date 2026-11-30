// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_TransformersStateExceptEval1000FFI

type tseFFI_vmState struct{ r0, r1, acc int }
type tseFFI_vmRes struct {
	st  tseFFI_vmState
	err string
}

func tseFFI_step(st tseFFI_vmState, op int) tseFFI_vmRes {
	switch op % 5 {
	case 0:
		return tseFFI_vmRes{st: tseFFI_vmState{(st.r0 + op*3 + 7) % 1000003, st.r1, (st.acc + st.r0) % 1000003}}
	case 1:
		return tseFFI_vmRes{st: tseFFI_vmState{st.r0, (st.r1 + st.r0 + 11) % 1000003, (st.acc + st.r1) % 1000003}}
	case 2:
		return tseFFI_vmRes{st: tseFFI_vmState{(st.r0*3 + st.r1 + 1) % 1000003, st.r1, st.acc}}
	case 3:
		var inner tseFFI_vmRes
		if op%15 == 3 {
			inner = tseFFI_vmRes{err: "trap"}
		} else {
			inner = tseFFI_vmRes{st: tseFFI_vmState{st.r0, st.r1, (st.acc + op) % 1000003}}
		}
		if inner.err != "" {
			return tseFFI_vmRes{st: tseFFI_vmState{st.r0, st.r1, (st.acc + 17) % 1000003}}
		}
		return inner
	default:
		return tseFFI_vmRes{st: tseFFI_vmState{st.r1, st.r0, (st.acc + st.r0 + st.r1) % 1000003}}
	}
}

func MakeAction(size int) func() func(int) int {
	return func() func(int) int {
		ops := make([]int, size)
		for i := range ops {
			ops[i] = (i*37 + 13) % 997
		}
		return func(count int) int {
			res := tseFFI_vmRes{st: tseFFI_vmState{42, 43, 0}}
			for i := 0; i < count; i++ {
				if res.err != "" {
					return -1
				}
				res = tseFFI_step(res.st, ops[i])
			}
			if res.err != "" {
				return -1
			}
			return (res.st.acc + res.st.r0*7 + res.st.r1*13) % 1000003
		}
	}
}
