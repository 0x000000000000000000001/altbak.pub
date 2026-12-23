// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_VmBrainfuckInterpFFI

type m07fp_instr interface{ m07fp_isInstr() }

type m07fp_incPtr struct{}
type m07fp_decPtr struct{}
type m07fp_incByte struct{}
type m07fp_decByte struct{}
type m07fp_emit struct{}
type m07fp_jmpZ struct{ target int }
type m07fp_jmpNZ struct{ target int }

func (m07fp_incPtr) m07fp_isInstr()  {}
func (m07fp_decPtr) m07fp_isInstr()  {}
func (m07fp_incByte) m07fp_isInstr() {}
func (m07fp_decByte) m07fp_isInstr() {}
func (m07fp_emit) m07fp_isInstr()    {}
func (m07fp_jmpZ) m07fp_isInstr()    {}
func (m07fp_jmpNZ) m07fp_isInstr()   {}

type m07fp_bfState struct {
	pc  int
	dp  int
	acc int
}

type m07fp_step struct {
	done bool
	next m07fp_bfState
	res  int
}

func m07fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m07fp_peekOr(idx int, arr []int) int {
	if idx >= 0 && idx < len(arr) {
		return arr[idx]
	}
	return 0
}

func m07fp_poke(idx, val int, arr []int) {
	if idx >= 0 && idx < len(arr) {
		arr[idx] = val
	}
}

func m07fp_tailRec(f func(m07fp_bfState) m07fp_step, init m07fp_bfState) int {
	st := init
	for {
		r := f(st)
		if r.done {
			return r.res
		}
		st = r.next
	}
}

func m07fp_parseLoop(src string, i, n int, ops *[]m07fp_instr, stk *[]int) {
	if i >= n {
		return
	}
	switch src[i] {
	case '>':
		*ops = append(*ops, m07fp_incPtr{})
	case '<':
		*ops = append(*ops, m07fp_decPtr{})
	case '+':
		*ops = append(*ops, m07fp_incByte{})
	case '-':
		*ops = append(*ops, m07fp_decByte{})
	case '.':
		*ops = append(*ops, m07fp_emit{})
	case '[':
		pos := len(*ops)
		*stk = append(*stk, pos)
		*ops = append(*ops, m07fp_jmpZ{target: 0})
	case ']':
		if len(*stk) > 0 {
			openPos := (*stk)[len(*stk)-1]
			*stk = (*stk)[:len(*stk)-1]
			pos := len(*ops)
			(*ops)[openPos] = m07fp_jmpZ{target: pos}
			*ops = append(*ops, m07fp_jmpNZ{target: openPos})
		}
	}
	m07fp_parseLoop(src, i+1, n, ops, stk)
}

func m07fp_parseBf(src string) []m07fp_instr {
	var ops []m07fp_instr
	var stk []int
	m07fp_parseLoop(src, 0, len(src), &ops, &stk)
	return ops
}

func m07fp_execBf(code []m07fp_instr) int {
	tape := make([]int, 256)
	n := len(code)
	return m07fp_tailRec(func(st m07fp_bfState) m07fp_step {
		if st.pc < 0 || st.pc >= n {
			return m07fp_step{done: true, res: st.acc}
		}
		switch instr := code[st.pc].(type) {
		case m07fp_incPtr:
			return m07fp_step{next: m07fp_bfState{pc: st.pc + 1, dp: st.dp + 1, acc: st.acc}}
		case m07fp_decPtr:
			return m07fp_step{next: m07fp_bfState{pc: st.pc + 1, dp: st.dp - 1, acc: st.acc}}
		case m07fp_incByte:
			v := m07fp_peekOr(st.dp, tape)
			m07fp_poke(st.dp, m07fp_mod(v+1, 256), tape)
			return m07fp_step{next: m07fp_bfState{pc: st.pc + 1, dp: st.dp, acc: st.acc}}
		case m07fp_decByte:
			v := m07fp_peekOr(st.dp, tape)
			m07fp_poke(st.dp, m07fp_mod(v+255, 256), tape)
			return m07fp_step{next: m07fp_bfState{pc: st.pc + 1, dp: st.dp, acc: st.acc}}
		case m07fp_emit:
			v := m07fp_peekOr(st.dp, tape)
			return m07fp_step{next: m07fp_bfState{pc: st.pc + 1, dp: st.dp, acc: m07fp_mod(st.acc*31+v, 1000003)}}
		case m07fp_jmpZ:
			v := m07fp_peekOr(st.dp, tape)
			nextPc := st.pc + 1
			if v == 0 {
				nextPc = instr.target + 1
			}
			return m07fp_step{next: m07fp_bfState{pc: nextPc, dp: st.dp, acc: st.acc}}
		case m07fp_jmpNZ:
			v := m07fp_peekOr(st.dp, tape)
			nextPc := st.pc + 1
			if v != 0 {
				nextPc = instr.target + 1
			}
			return m07fp_step{next: m07fp_bfState{pc: nextPc, dp: st.dp, acc: st.acc}}
		default:
			return m07fp_step{done: true, res: st.acc}
		}
	}, m07fp_bfState{pc: 0, dp: 0, acc: 0})
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		src := "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>."
		return func(_ int) int {
			return m07fp_execBf(m07fp_parseBf(src))
		}
	}
}
