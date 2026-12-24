# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(_size: int):
    src = "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>."
    src_len = len(src)

    def _run(_count: int) -> int:
        # Opcodes: 0='>', 1='<', 2='+', 3='-', 4='.', 5='[', 6=']'
        ops = [0] * src_len
        jmp = [0] * src_len
        stk = [0] * src_len
        sp = 0
        nops = 0
        for ch in src:
            if ch == ">":
                ops[nops] = 0
                nops += 1
            elif ch == "<":
                ops[nops] = 1
                nops += 1
            elif ch == "+":
                ops[nops] = 2
                nops += 1
            elif ch == "-":
                ops[nops] = 3
                nops += 1
            elif ch == ".":
                ops[nops] = 4
                nops += 1
            elif ch == "[":
                stk[sp] = nops
                sp += 1
                jmp[nops] = 0
                ops[nops] = 5
                nops += 1
            elif ch == "]":
                sp -= 1
                o = stk[sp]
                jmp[o] = nops
                jmp[nops] = o
                ops[nops] = 6
                nops += 1

        tape = bytearray(256)
        pc = 0
        dp = 0
        acc = 0
        while pc < nops:
            op = ops[pc]
            if op == 0:
                dp += 1
                pc += 1
            elif op == 1:
                dp -= 1
                pc += 1
            elif op == 2:
                tape[dp] = (tape[dp] + 1) & 255
                pc += 1
            elif op == 3:
                tape[dp] = (tape[dp] + 255) & 255
                pc += 1
            elif op == 4:
                acc = (acc * 31 + tape[dp]) % 1000003
                pc += 1
            elif op == 5:
                pc = jmp[pc] + 1 if tape[dp] == 0 else pc + 1
            else:
                pc = jmp[pc] + 1 if tape[dp] != 0 else pc + 1
        return acc

    return _run
