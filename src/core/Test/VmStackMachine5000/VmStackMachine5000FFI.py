# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class _FpOp:
    tag: int
    arg: int = 0


@dataclass(frozen=True, slots=True)
class _FpState:
    pc: int
    sp: int


@dataclass(frozen=True, slots=True)
class _FpStep:
    done: bool
    next_st: _FpState | None
    res: int


def _i32(x: int) -> int:
    return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


def _peek_or(idx: int, arr: list[int]) -> int:
    return arr[idx] if 0 <= idx < len(arr) else 0


def _poke(idx: int, val: int, arr: list[int]) -> None:
    if 0 <= idx < len(arr):
        arr[idx] = val


def _tail_rec(f, init: _FpState) -> int:
    st = init
    while True:
        r = f(st)
        if r.done:
            return r.res
        assert r.next_st is not None
        st = r.next_st


def makeAction(size: int):
    # Tags: 0=Push, 1=Add, 2=Sub, 3=Mul, 4=Mod, 5=Dup, 6=Swap, 7=Load, 8=Store, 9=Jnz, 10=Halt
    prog = (
        _FpOp(0, size), _FpOp(8, 0),
        _FpOp(0, 1), _FpOp(8, 1),
        _FpOp(0, 2), _FpOp(8, 2),
        _FpOp(0, 0), _FpOp(8, 3),
        _FpOp(7, 1), _FpOp(7, 2), _FpOp(1), _FpOp(4, 1000003), _FpOp(5),
        _FpOp(7, 3), _FpOp(1), _FpOp(4, 1000003), _FpOp(8, 3),
        _FpOp(7, 2), _FpOp(8, 1),
        _FpOp(8, 2),
        _FpOp(7, 1), _FpOp(7, 2), _FpOp(6), _FpOp(2), _FpOp(0, 1000003), _FpOp(1), _FpOp(4, 1000003),
        _FpOp(7, 3), _FpOp(1), _FpOp(4, 1000003), _FpOp(8, 3),
        _FpOp(7, 0), _FpOp(0, 1), _FpOp(2), _FpOp(5), _FpOp(8, 0),
        _FpOp(9, 8),
        _FpOp(7, 3), _FpOp(10),
    )
    prog_len = len(prog)

    def _run(_count: int) -> int:
        stack = [0] * 64
        regs = [0] * 8

        def step(st: _FpState) -> _FpStep:
            if st.pc < 0 or st.pc >= prog_len:
                return _FpStep(True, None, _peek_or(3, regs))
            op = prog[st.pc]
            tag = op.tag
            if tag == 10:
                return _FpStep(
                    True,
                    None,
                    _peek_or(st.sp - 1, stack) if st.sp > 0 else _peek_or(3, regs),
                )
            if tag == 0:
                _poke(st.sp, op.arg, stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp + 1), 0)
            if tag == 1:
                b = _peek_or(st.sp - 1, stack)
                a = _peek_or(st.sp - 2, stack)
                _poke(st.sp - 2, a + b, stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp - 1), 0)
            if tag == 2:
                b = _peek_or(st.sp - 1, stack)
                a = _peek_or(st.sp - 2, stack)
                _poke(st.sp - 2, a - b, stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp - 1), 0)
            if tag == 3:
                b = _peek_or(st.sp - 1, stack)
                a = _peek_or(st.sp - 2, stack)
                _poke(st.sp - 2, _i32(a * b), stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp - 1), 0)
            if tag == 4:
                a = _peek_or(st.sp - 1, stack)
                _poke(st.sp - 1, a % op.arg, stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp), 0)
            if tag == 5:
                a = _peek_or(st.sp - 1, stack)
                _poke(st.sp, a, stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp + 1), 0)
            if tag == 6:
                b = _peek_or(st.sp - 1, stack)
                a = _peek_or(st.sp - 2, stack)
                _poke(st.sp - 2, b, stack)
                _poke(st.sp - 1, a, stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp), 0)
            if tag == 7:
                v = _peek_or(op.arg, regs)
                _poke(st.sp, v, stack)
                return _FpStep(False, _FpState(st.pc + 1, st.sp + 1), 0)
            if tag == 8:
                v = _peek_or(st.sp - 1, stack)
                _poke(op.arg, v, regs)
                return _FpStep(False, _FpState(st.pc + 1, st.sp - 1), 0)
            if tag == 9:
                v = _peek_or(st.sp - 1, stack)
                return _FpStep(False, _FpState(op.arg if v != 0 else st.pc + 1, st.sp - 1), 0)
            return _FpStep(True, None, _peek_or(3, regs))

        return _tail_rec(step, _FpState(0, 0))

    return _run
