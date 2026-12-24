# FP-style native Python implementation; preparation is outside the timed action.

from typing import NamedTuple

MOD = 1000003


class _Cmd(NamedTuple):
    tag: int
    arg: int = 0
    k: object = None
    next_free: "_Free | None" = None


class _Free(NamedTuple):
    tag: int
    val: int = 0
    cmd: _Cmd | None = None
    sub: "_Free | None" = None
    cont: object = None


class _Cont(NamedTuple):
    k: object
    rest: "_Cont | None"


def _pure(a: int) -> _Free:
    return _Free(0, a)


def _bind_free(m: _Free, k) -> _Free:
    return _Free(2, 0, None, m, k)


def _get_state() -> _Free:
    return _Free(1, 0, _Cmd(0, 0, _pure, None))


def _put_state(s: int) -> _Free:
    return _Free(1, 0, _Cmd(1, s, None, _pure(s)))


def _emit_val(v: int) -> _Free:
    return _Free(1, 0, _Cmd(2, v, None, _pure(v)))


def _step_program(x: int) -> _Free:
    def _after_get(s: int) -> _Free:
        s_next = (s + x * 3 + 7) % MOD
        return _bind_free(
            _put_state(s_next),
            lambda _u: _emit_val(s_next) if x % 4 == 0 else _pure(s_next),
        )

    return _bind_free(_get_state(), _after_get)


def _make_step_cont(idx: int):
    return lambda _u: _step_program(idx)


def _build_chain(n: int, acc0: _Free) -> _Free:
    acc = acc0
    for i in range(n):
        acc = _bind_free(acc, _make_step_cont(i))
    return acc


def _run_free(st0: int, em0: int, prog0: _Free) -> int:
    st = st0
    em = em0
    prog = prog0
    stk: _Cont | None = None
    while True:
        tag = prog.tag
        if tag == 0:
            if stk is None:
                return (st * 7 + em) % MOD
            k = stk.k
            stk = stk.rest
            prog = k(prog.val)  # type: ignore[operator]
        elif tag == 2:
            stk = _Cont(prog.cont, stk)
            assert prog.sub is not None
            prog = prog.sub
        else:
            cmd = prog.cmd
            assert cmd is not None
            if cmd.tag == 0:
                prog = cmd.k(st)  # type: ignore[operator]
            elif cmd.tag == 1:
                st = cmd.arg
                assert cmd.next_free is not None
                prog = cmd.next_free
            else:
                em = (em * 31 + cmd.arg) % MOD
                assert cmd.next_free is not None
                prog = cmd.next_free


def makeAction(_size: int):
    def _run(count: int) -> int:
        prog = _build_chain(count, _pure(0))
        return _run_free(17, 0, prog)

    return _run
