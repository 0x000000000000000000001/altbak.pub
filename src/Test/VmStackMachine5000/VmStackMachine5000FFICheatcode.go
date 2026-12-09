// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_VmStackMachine5000FFICheatcode

const (
	m06imp_push uint8 = iota
	m06imp_add
	m06imp_sub
	m06imp_mul
	m06imp_modOp
	m06imp_dup
	m06imp_swap
	m06imp_load
	m06imp_store
	m06imp_jnz
	m06imp_halt
)

type m06imp_op struct {
	op  uint8
	arg int
}

func m06imp_mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func MakeAction(iters int) func() func(int) int {
	return func() func(int) int {
		prog := []m06imp_op{
			{m06imp_push, iters}, {m06imp_store, 0},
			{m06imp_push, 1}, {m06imp_store, 1},
			{m06imp_push, 2}, {m06imp_store, 2},
			{m06imp_push, 0}, {m06imp_store, 3},
			{m06imp_load, 1}, {m06imp_load, 2}, {m06imp_add, 0}, {m06imp_modOp, 1000003}, {m06imp_dup, 0},
			{m06imp_load, 3}, {m06imp_add, 0}, {m06imp_modOp, 1000003}, {m06imp_store, 3},
			{m06imp_load, 2}, {m06imp_store, 1},
			{m06imp_store, 2},
			{m06imp_load, 1}, {m06imp_load, 2}, {m06imp_swap, 0}, {m06imp_sub, 0}, {m06imp_push, 1000003}, {m06imp_add, 0}, {m06imp_modOp, 1000003},
			{m06imp_load, 3}, {m06imp_add, 0}, {m06imp_modOp, 1000003}, {m06imp_store, 3},
			{m06imp_load, 0}, {m06imp_push, 1}, {m06imp_sub, 0}, {m06imp_dup, 0}, {m06imp_store, 0},
			{m06imp_jnz, 8},
			{m06imp_load, 3}, {m06imp_halt, 0},
		}
		progLen := len(prog)
		return func(_ int) int {
			var stack [64]int
			var regs [8]int
			pc, sp := 0, 0
			for pc < progLen {
				o := prog[pc]
				switch o.op {
				case m06imp_halt:
					if sp > 0 {
						return stack[sp-1]
					}
					return regs[3]
				case m06imp_push:
					stack[sp] = o.arg
					sp++
					pc++
				case m06imp_add:
					stack[sp-2] += stack[sp-1]
					sp--
					pc++
				case m06imp_sub:
					stack[sp-2] -= stack[sp-1]
					sp--
					pc++
				case m06imp_mul:
					stack[sp-2] *= stack[sp-1]
					sp--
					pc++
				case m06imp_modOp:
					stack[sp-1] = m06imp_mod(stack[sp-1], o.arg)
					pc++
				case m06imp_dup:
					stack[sp] = stack[sp-1]
					sp++
					pc++
				case m06imp_swap:
					stack[sp-2], stack[sp-1] = stack[sp-1], stack[sp-2]
					pc++
				case m06imp_load:
					stack[sp] = regs[o.arg]
					sp++
					pc++
				case m06imp_store:
					sp--
					regs[o.arg] = stack[sp]
					pc++
				case m06imp_jnz:
					sp--
					if stack[sp] != 0 {
						pc = o.arg
					} else {
						pc++
					}
				}
			}
			return regs[3]
		}
	}
}
