// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_VmStackMachine5000FFI

type m06fp_op interface{ m06fp_isOp() }

type m06fp_push struct{ v int }
type m06fp_add struct{}
type m06fp_sub struct{}
type m06fp_mul struct{}
type m06fp_modOp struct{ m int }
type m06fp_dup struct{}
type m06fp_swap struct{}
type m06fp_load struct{ r int }
type m06fp_store struct{ r int }
type m06fp_jnz struct{ target int }
type m06fp_halt struct{}

func (m06fp_push) m06fp_isOp()  {}
func (m06fp_add) m06fp_isOp()   {}
func (m06fp_sub) m06fp_isOp()   {}
func (m06fp_mul) m06fp_isOp()   {}
func (m06fp_modOp) m06fp_isOp() {}
func (m06fp_dup) m06fp_isOp()   {}
func (m06fp_swap) m06fp_isOp()  {}
func (m06fp_load) m06fp_isOp()  {}
func (m06fp_store) m06fp_isOp() {}
func (m06fp_jnz) m06fp_isOp()   {}
func (m06fp_halt) m06fp_isOp()  {}

type m06fp_vmState struct {
	pc int
	sp int
}

type m06fp_step struct {
	done bool
	next m06fp_vmState
	res  int
}

func m06fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m06fp_peekOr(idx int, arr []int) int {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0
}

func m06fp_poke(idx, val int, arr []int) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m06fp_tailRec(f func(m06fp_vmState) m06fp_step, init m06fp_vmState) int {
	st := init
	for {
		r := f(st)
		if r.done {
			return r.res
		}
		st = r.next
	}
}

func m06fp_buildProgram(iters int) []m06fp_op {
	return []m06fp_op{
		m06fp_push{iters}, m06fp_store{0},
		m06fp_push{1}, m06fp_store{1},
		m06fp_push{2}, m06fp_store{2},
		m06fp_push{0}, m06fp_store{3},
		m06fp_load{1}, m06fp_load{2}, m06fp_add{}, m06fp_modOp{1000003}, m06fp_dup{},
		m06fp_load{3}, m06fp_add{}, m06fp_modOp{1000003}, m06fp_store{3},
		m06fp_load{2}, m06fp_store{1},
		m06fp_store{2},
		m06fp_load{1}, m06fp_load{2}, m06fp_swap{}, m06fp_sub{}, m06fp_push{1000003}, m06fp_add{}, m06fp_modOp{1000003},
		m06fp_load{3}, m06fp_add{}, m06fp_modOp{1000003}, m06fp_store{3},
		m06fp_load{0}, m06fp_push{1}, m06fp_sub{}, m06fp_dup{}, m06fp_store{0},
		m06fp_jnz{8},
		m06fp_load{3}, m06fp_halt{},
	}
}

func m06fp_runVm(prog []m06fp_op) int {
	stack := make([]int, 64)
	regs := make([]int, 8)
	return m06fp_tailRec(func(st m06fp_vmState) m06fp_step {
		if st.pc < 0 || st.pc >= len(prog) {
			return m06fp_step{done: true, res: m06fp_peekOr(3, regs)}
		}
		switch op := prog[st.pc].(type) {
		case m06fp_halt:
			if st.sp > 0 {
				return m06fp_step{done: true, res: m06fp_peekOr(st.sp-1, stack)}
			}
			return m06fp_step{done: true, res: m06fp_peekOr(3, regs)}
		case m06fp_push:
			m06fp_poke(st.sp, op.v, stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp + 1}}
		case m06fp_add:
			b := m06fp_peekOr(st.sp-1, stack)
			a := m06fp_peekOr(st.sp-2, stack)
			m06fp_poke(st.sp-2, a+b, stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp - 1}}
		case m06fp_sub:
			b := m06fp_peekOr(st.sp-1, stack)
			a := m06fp_peekOr(st.sp-2, stack)
			m06fp_poke(st.sp-2, a-b, stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp - 1}}
		case m06fp_mul:
			b := m06fp_peekOr(st.sp-1, stack)
			a := m06fp_peekOr(st.sp-2, stack)
			m06fp_poke(st.sp-2, a*b, stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp - 1}}
		case m06fp_modOp:
			a := m06fp_peekOr(st.sp-1, stack)
			m06fp_poke(st.sp-1, m06fp_mod(a, op.m), stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp}}
		case m06fp_dup:
			a := m06fp_peekOr(st.sp-1, stack)
			m06fp_poke(st.sp, a, stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp + 1}}
		case m06fp_swap:
			b := m06fp_peekOr(st.sp-1, stack)
			a := m06fp_peekOr(st.sp-2, stack)
			m06fp_poke(st.sp-2, b, stack)
			m06fp_poke(st.sp-1, a, stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp}}
		case m06fp_load:
			v := m06fp_peekOr(op.r, regs)
			m06fp_poke(st.sp, v, stack)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp + 1}}
		case m06fp_store:
			v := m06fp_peekOr(st.sp-1, stack)
			m06fp_poke(op.r, v, regs)
			return m06fp_step{next: m06fp_vmState{pc: st.pc + 1, sp: st.sp - 1}}
		case m06fp_jnz:
			v := m06fp_peekOr(st.sp-1, stack)
			nextPc := st.pc + 1
			if v != 0 {
				nextPc = op.target
			}
			return m06fp_step{next: m06fp_vmState{pc: nextPc, sp: st.sp - 1}}
		default:
			return m06fp_step{done: true, res: m06fp_peekOr(3, regs)}
		}
	}, m06fp_vmState{pc: 0, sp: 0})
}

func MakeAction(iters int) func() func(int) int {
	return func() func(int) int {
		prog := m06fp_buildProgram(iters)
		return func(_ int) int {
			return m06fp_runVm(prog)
		}
	}
}
