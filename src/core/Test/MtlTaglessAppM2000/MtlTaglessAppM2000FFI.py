# FP-style native Python implementation (monadic AppM combinators); preparation is outside the timed action.

from typing import Any, Callable, NamedTuple


class Cfg(NamedTuple):
    mul: int
    bias: int
    limit: int


class State(NamedTuple):
    balance: int
    fee_acc: int
    tx_count: int
    streak: int


class Result(NamedTuple):
    ok: bool
    err: int
    val: Any
    state: State | None


AppM = Callable[[Cfg, State], Result]


def _pure(a: Any) -> AppM:
    return lambda _cfg, st: Result(True, 0, a, st)


def _bind(m: AppM, f: Callable[[Any], AppM]) -> AppM:
    def _step(cfg: Cfg, st: State) -> Result:
        r = m(cfg, st)
        if not r.ok or r.state is None:
            return Result(False, r.err, None, None)
        return f(r.val)(cfg, r.state)

    return _step


def _ask() -> AppM:
    return lambda cfg, st: Result(True, 0, cfg, st)


def _get() -> AppM:
    return lambda _cfg, st: Result(True, 0, st, st)


def _put(next_state: State) -> AppM:
    return lambda _cfg, _st: Result(True, 0, None, next_state)


def _modify(f: Callable[[State], State]) -> AppM:
    return lambda _cfg, st: Result(True, 0, None, f(st))


def _fail(err: int) -> AppM:
    return lambda _cfg, _st: Result(False, err, None, None)


def _catch_err(m: AppM, handler: Callable[[int], AppM]) -> AppM:
    def _step(cfg: Cfg, st: State) -> Result:
        r = m(cfg, st)
        if r.ok:
            return r
        return handler(r.err)(cfg, st)

    return _step


def _apply_bonus(delta: int) -> AppM:
    return _bind(
        _ask(),
        lambda cfg: _bind(
            _get(),
            lambda st: _put(
                State(
                    (st.balance + ((st.streak * cfg.mul + delta + cfg.bias) % 97)) % 1000003,
                    st.fee_acc,
                    st.tx_count,
                    st.streak + 1,
                )
            ),
        ),
    )


def _step_tx(i: int) -> AppM:
    def _after_ask(cfg: Cfg) -> AppM:
        def _after_get(st: State) -> AppM:
            amount = (i * cfg.mul + cfg.bias + st.tx_count * 7) % 1009
            fee = (amount + st.streak * 3) % 41

            def _after_modify(_unit: Any) -> AppM:
                if amount > cfg.limit and i % 5 == 0:
                    return _fail((amount - cfg.limit) % 251)
                if i % 3 == 0:
                    return _apply_bonus(fee)
                return _pure(None)

            return _bind(
                _modify(
                    lambda s: State(
                        (s.balance + amount) % 1000003,
                        (s.fee_acc + fee) % 1000003,
                        s.tx_count + 1,
                        s.streak,
                    )
                ),
                _after_modify,
            )

        return _bind(_get(), _after_get)

    return _bind(_ask(), _after_ask)


def makeAction(_size: int) -> Callable[[int], int]:
    cfg0 = Cfg(17, 31, 650)
    st0 = State(100, 0, 0, 1)

    def _run(n: int) -> int:
        st = st0
        for i in range(n):
            act = _catch_err(
                _step_tx(i),
                lambda code: _modify(
                    lambda s: State(
                        s.balance,
                        (s.fee_acc + code + 1) % 1000003,
                        s.tx_count,
                        0,
                    )
                ),
            )
            r = act(cfg0, st)
            if not r.ok or r.state is None:
                return r.err
            st = r.state
        return (st.balance + st.fee_acc * 3 + st.tx_count * 7 + st.streak * 13) % 1000003

    return _run
