# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _catch_effect(handler, action) -> int:
    try:
        return action()
    except RuntimeError as e:
        return handler(e)


def _boom() -> int:
    raise RuntimeError("boom")


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        return reduce(
            lambda acc, i: acc + i + _catch_effect(lambda e: len(str(e)), _boom),
            range(1, count + 1),
            0,
        )

    return _run
