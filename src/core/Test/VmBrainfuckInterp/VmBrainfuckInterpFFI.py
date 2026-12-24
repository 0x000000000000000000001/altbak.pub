# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class _FpInstr:
    tag: int
    target: int = 0


@dataclass(frozen=True, slots=True)
class _FpState:
    pc: int
    dp: int
    acc: int


@dataclass(frozen=True, slots=True)
class _FpStep:
    done: bool
    next_st: _FpState | None
    res: int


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


# Tags: 0=IncPtr, 1=DecPtr, 2=IncByte, 3=DecByte, 4=Emit, 5=JmpZ, 6=JmpNZ
def _parse_loop(src: str, i: int, n: int, ops: list[_FpInstr], stk: list[int]) -> None:
    if i >= n:
        return
    ch = src[i]
    if ch == ">":
        ops.append(_FpInstr(0))
    elif ch == "<":
        ops.append(_FpInstr(1))
    elif ch == "+":
        ops.append(_FpInstr(2))
    elif ch == "-":
        ops.append(_FpInstr(3))
    elif ch == ".":
        ops.append(_FpInstr(4))
    elif ch == "[":
        pos = len(ops)
        stk.append(pos)
        ops.append(_FpInstr(5, 0))
    elif ch == "]":
        if stk:
            open_pos = stk.pop()
            pos = len(ops)
            ops[open_pos] = _FpInstr(5, pos)
            ops.append(_FpInstr(6, open_pos))
    _parse_loop(src, i + 1, n, ops, stk)


def _parse_bf(src: str) -> tuple[_FpInstr, ...]:
    ops: list[_FpInstr] = []
    stk: list[int] = []
    _parse_loop(src, 0, len(src), ops, stk)
    return tuple(ops)


def _exec_bf(code: tuple[_FpInstr, ...]) -> int:
    tape = [0] * 256
    n = len(code)

    def step(st: _FpState) -> _FpStep:
        if st.pc < 0 or st.pc >= n:
            return _FpStep(True, None, st.acc)
        instr = code[st.pc]
        tag = instr.tag
        if tag == 0:
            return _FpStep(False, _FpState(st.pc + 1, st.dp + 1, st.acc), 0)
        if tag == 1:
            return _FpStep(False, _FpState(st.pc + 1, st.dp - 1, st.acc), 0)
        if tag == 2:
            v = _peek_or(st.dp, tape)
            _poke(st.dp, (v + 1) % 256, tape)
            return _FpStep(False, _FpState(st.pc + 1, st.dp, st.acc), 0)
        if tag == 3:
            v = _peek_or(st.dp, tape)
            _poke(st.dp, (v + 255) % 256, tape)
            return _FpStep(False, _FpState(st.pc + 1, st.dp, st.acc), 0)
        if tag == 4:
            v = _peek_or(st.dp, tape)
            return _FpStep(False, _FpState(st.pc + 1, st.dp, (st.acc * 31 + v) % 1000003), 0)
        if tag == 5:
            v = _peek_or(st.dp, tape)
            next_pc = instr.target + 1 if v == 0 else st.pc + 1
            return _FpStep(False, _FpState(next_pc, st.dp, st.acc), 0)
        if tag == 6:
            v = _peek_or(st.dp, tape)
            next_pc = instr.target + 1 if v != 0 else st.pc + 1
            return _FpStep(False, _FpState(next_pc, st.dp, st.acc), 0)
        return _FpStep(True, None, st.acc)

    return _tail_rec(step, _FpState(0, 0, 0))


def makeAction(_size: int):
    src = "+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>."

    def _run(_count: int) -> int:
        return _exec_bf(_parse_bf(src))

    return _run
