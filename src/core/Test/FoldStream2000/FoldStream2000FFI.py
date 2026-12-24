# FP-style native Python implementation (composed CPS streams and existential fold);
# preparation is outside the timed action.

from functools import reduce


def _stream_range(start: int, end: int):
    def _run(yield_fn) -> None:
        for i in range(start, end):
            yield_fn(i)

    return _run


def _stream_map(s, f):
    def _run(yield_fn) -> None:
        s(lambda a: yield_fn(f(a)))

    return _run


def _stream_filter(s, pred):
    def _run(yield_fn) -> None:
        def _emit(a) -> None:
            if pred(a):
                yield_fn(a)

        s(_emit)

    return _run


def _stream_map_maybe(s, f):
    def _run(yield_fn) -> None:
        def _emit(a) -> None:
            b = f(a)
            if b is not None:
                yield_fn(b)

        s(_emit)

    return _run


def _mk_fold(step, init, extract):
    def _fold(s) -> int:
        st = init

        def _consume(a) -> None:
            nonlocal st
            st = step(st, a)

        s(_consume)
        return extract(st)

    return _fold


def _combined_step(st, a: int):
    total_sum, cnt, w, mm = st
    w_idx, w_acc = w
    empty, lo, hi = mm
    next_mm = (False, a, a) if empty else (False, a if a < lo else lo, a if a > hi else hi)
    return (
        (total_sum + a) % 1000003,
        cnt + 1,
        (w_idx + 1, (w_acc + a * ((w_idx % 17) + 1)) % 1000003),
        next_mm,
    )


_COMBINED_INIT = (0, 0, (0, 0), (True, 0, 0))


def _combined_extract(st) -> int:
    total_sum, cnt, w, mm = st
    return (total_sum + cnt * 17 + w[1] * 3 + (mm[2] - mm[1])) % 1000003


_COMBINED = _mk_fold(_combined_step, _COMBINED_INIT, _combined_extract)


def makeAction(size: int):
    _ = size

    def _run(length: int) -> int:
        def _round(acc: int, _r: int) -> int:
            seed = acc
            s = _stream_map_maybe(
                _stream_filter(
                    _stream_map(_stream_range(0, length), lambda k: (k * 13 + seed + 7) % 1009),
                    lambda v: v % 3 != 0,
                ),
                lambda v: None if v % 7 == 0 else (v * 5 + 11) % 10007,
            )
            return (acc + _COMBINED(s)) % 1000003

        return reduce(_round, range(40), 0)

    return _run
