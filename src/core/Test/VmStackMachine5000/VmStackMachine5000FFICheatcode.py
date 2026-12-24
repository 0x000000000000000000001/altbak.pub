# Imperative native Python implementation; preparation is outside the timed action.


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def makeAction(size: int):
    # Opcodes: 0=Push, 1=Add, 2=Sub, 3=Mul, 4=Mod, 5=Dup, 6=Swap, 7=Load, 8=Store, 9=Jnz, 10=Halt
    ops = (
        0, 8,
        0, 8,
        0, 8,
        0, 8,
        7, 7, 1, 4, 5,
        7, 1, 4, 8,
        7, 8,
        8,
        7, 7, 6, 2, 0, 1, 4,
        7, 1, 4, 8,
        7, 0, 2, 5, 8,
        9,
        7, 10,
    )
    args = (
        size, 0,
        1, 1,
        2, 2,
        0, 3,
        1, 2, 0, 1000003, 0,
        3, 0, 1000003, 3,
        2, 1,
        2,
        1, 2, 0, 0, 1000003, 0, 1000003,
        3, 0, 1000003, 3,
        0, 1, 0, 0, 0,
        8,
        3, 0,
    )
    prog_len = len(ops)

    def _run(_count: int) -> int:
        stack = [0] * 64
        regs = [0] * 8
        pc = 0
        sp = 0
        while pc < prog_len:
            op = ops[pc]
            if op == 10:
                return stack[sp - 1] if sp > 0 else regs[3]
            if op == 0:
                stack[sp] = args[pc]
                sp += 1
                pc += 1
            elif op == 1:
                stack[sp - 2] += stack[sp - 1]
                sp -= 1
                pc += 1
            elif op == 2:
                stack[sp - 2] -= stack[sp - 1]
                sp -= 1
                pc += 1
            elif op == 3:
                stack[sp - 2] = _i32(stack[sp - 2] * stack[sp - 1])
                sp -= 1
                pc += 1
            elif op == 4:
                stack[sp - 1] %= args[pc]
                pc += 1
            elif op == 5:
                stack[sp] = stack[sp - 1]
                sp += 1
                pc += 1
            elif op == 6:
                stack[sp - 2], stack[sp - 1] = stack[sp - 1], stack[sp - 2]
                pc += 1
            elif op == 7:
                stack[sp] = regs[args[pc]]
                sp += 1
                pc += 1
            elif op == 8:
                sp -= 1
                regs[args[pc]] = stack[sp]
                pc += 1
            elif op == 9:
                sp -= 1
                pc = args[pc] if stack[sp] != 0 else pc + 1
        return regs[3]

    return _run
