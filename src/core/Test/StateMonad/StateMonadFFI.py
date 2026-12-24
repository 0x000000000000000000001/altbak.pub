# FP-style native Python implementation (State monad combinators).

from typing import Any, Callable, NamedTuple


class StateResult(NamedTuple):
    val: Any
    state: int


StateM = Callable[[int], StateResult]


def _run_state(state_m: StateM, s: int) -> StateResult:
    return state_m(s)


def _bind_state(state_m: StateM, g: Callable[[Any], StateM]) -> StateM:
    def _step(s: int) -> StateResult:
        r1 = state_m(s)
        return g(r1.val)(r1.state)

    return _step


def _pure_state(a: Any) -> StateM:
    return lambda s: StateResult(a, s)


def _get(s: int) -> StateResult:
    return StateResult(s, s)


def _put(next_s: int) -> StateM:
    return lambda _s: StateResult(None, next_s)


def _modify(f: Callable[[int], int]) -> StateM:
    return _bind_state(_get, lambda s: _put(f(s)))


def _chain_modifications(n: int) -> StateM:
    if n == 0:
        return _pure_state(None)
    return _bind_state(_modify(lambda x: x + 1), lambda _ignore: _chain_modifications(n - 1))


def _run_many_times(n: int, depth: int, acc: int) -> int:
    curr_n = n
    curr_acc = acc
    while curr_n > 0:
        curr_acc += _run_state(_chain_modifications(depth), 0).state
        curr_n -= 1
    return curr_acc


def runStateMonadFFI(limit: int) -> int:
    return _run_many_times(20, int(limit), 0)
