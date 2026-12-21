// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_VmBrainfuckInterpFFICheatcode

func MakeAction(_ int) func() func(int) int {
	return func() func(int) int {
		src := "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>."
		return func(_ int) int {
			var ops [256]byte
			var jmp [256]int
			var stk [64]int
			sp, nops := 0, 0
			for i := 0; i < len(src); i++ {
				c := src[i]
				switch c {
				case '>', '<', '+', '-', '.':
					ops[nops] = c
					nops++
				case '[':
					stk[sp] = nops
					sp++
					ops[nops] = '['
					nops++
				case ']':
					sp--
					o := stk[sp]
					jmp[o] = nops
					jmp[nops] = o
					ops[nops] = ']'
					nops++
				}
			}
			var tape [256]int
			pc, dp, acc := 0, 0, 0
			for pc < nops {
				switch ops[pc] {
				case '>':
					dp++
					pc++
				case '<':
					dp--
					pc++
				case '+':
					tape[dp] = (tape[dp] + 1) & 255
					pc++
				case '-':
					tape[dp] = (tape[dp] + 255) & 255
					pc++
				case '.':
					acc = (acc*31 + tape[dp]) % 1000003
					pc++
				case '[':
					if tape[dp] == 0 {
						pc = jmp[pc] + 1
					} else {
						pc++
					}
				case ']':
					if tape[dp] != 0 {
						pc = jmp[pc] + 1
					} else {
						pc++
					}
				}
			}
			return acc
		}
	}
}
