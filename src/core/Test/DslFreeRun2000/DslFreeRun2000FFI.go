// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_DslFreeRun2000FFI

type m10fp_cmdTag uint8

const (
	m10fp_getStateCmd m10fp_cmdTag = iota
	m10fp_putStateCmd
	m10fp_emitValCmd
)

type m10fp_cmd struct {
	tag  m10fp_cmdTag
	arg  int
	k    func(int) *m10fp_free
	next *m10fp_free
}

type m10fp_freeTag uint8

const (
	m10fp_pureTag m10fp_freeTag = iota
	m10fp_impureTag
	m10fp_bindTag
)

type m10fp_free struct {
	tag  m10fp_freeTag
	val  int
	cmd  *m10fp_cmd
	sub  *m10fp_free
	cont func(int) *m10fp_free
}

type m10fp_contStack struct {
	k    func(int) *m10fp_free
	rest *m10fp_contStack
}

func m10fp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func m10fp_pure(a int) *m10fp_free {
	return &m10fp_free{tag: m10fp_pureTag, val: a}
}

func m10fp_bindFree(m *m10fp_free, k func(int) *m10fp_free) *m10fp_free {
	return &m10fp_free{tag: m10fp_bindTag, sub: m, cont: k}
}

func m10fp_getState() *m10fp_free {
	return &m10fp_free{
		tag: m10fp_impureTag,
		cmd: &m10fp_cmd{tag: m10fp_getStateCmd, k: m10fp_pure},
	}
}

func m10fp_putState(s int) *m10fp_free {
	return &m10fp_free{
		tag: m10fp_impureTag,
		cmd: &m10fp_cmd{tag: m10fp_putStateCmd, arg: s, next: m10fp_pure(s)},
	}
}

func m10fp_emitVal(v int) *m10fp_free {
	return &m10fp_free{
		tag: m10fp_impureTag,
		cmd: &m10fp_cmd{tag: m10fp_emitValCmd, arg: v, next: m10fp_pure(v)},
	}
}

func m10fp_stepProgram(x int) *m10fp_free {
	return m10fp_bindFree(m10fp_getState(), func(s int) *m10fp_free {
		sNext := m10fp_mod(s+x*3+7, 1000003)
		return m10fp_bindFree(m10fp_putState(sNext), func(_ int) *m10fp_free {
			if m10fp_mod(x, 4) == 0 {
				return m10fp_emitVal(sNext)
			}
			return m10fp_pure(sNext)
		})
	})
}

func m10fp_buildChain(i, n int, acc *m10fp_free) *m10fp_free {
	for i < n {
		idx := i
		acc = m10fp_bindFree(acc, func(_ int) *m10fp_free {
			return m10fp_stepProgram(idx)
		})
		i++
	}
	return acc
}

func m10fp_runFree(st0, emitted0 int, prog0 *m10fp_free) int {
	st := st0
	em := emitted0
	prog := prog0
	var stk *m10fp_contStack
	for {
		switch prog.tag {
		case m10fp_pureTag:
			if stk == nil {
				return m10fp_mod(st*7+em, 1000003)
			}
			k := stk.k
			stk = stk.rest
			prog = k(prog.val)
		case m10fp_bindTag:
			stk = &m10fp_contStack{k: prog.cont, rest: stk}
			prog = prog.sub
		default:
			cmd := prog.cmd
			switch cmd.tag {
			case m10fp_getStateCmd:
				prog = cmd.k(st)
			case m10fp_putStateCmd:
				st = cmd.arg
				prog = cmd.next
			default:
				em = m10fp_mod(em*31+cmd.arg, 1000003)
				prog = cmd.next
			}
		}
	}
}

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		return func(n int) int {
			prog := m10fp_buildChain(0, n, m10fp_pure(0))
			return m10fp_runFree(17, 0, prog)
		}
	}
}
