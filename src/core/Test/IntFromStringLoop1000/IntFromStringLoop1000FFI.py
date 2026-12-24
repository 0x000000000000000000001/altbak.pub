# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import re

_INT_RE = re.compile(r"^-?\d+\Z")


def _parse_strict_int(s: str) -> int | None:
    if _INT_RE.match(s) is None:
        return None
    v = int(s)
    return v if -2147483648 <= v <= 2147483647 else None


def _make_sample(i: int) -> str:
    r = i % 4
    if r == 0:
        return str(i * 13 + 7)
    if r == 1:
        return str(-(i * 7 + 3))
    if r == 2:
        return f"notanint{i}"
    return str(i * 5 + 11)


def makeAction(size: int):
    samples = tuple(_make_sample(i) for i in range(size))

    def _run(count: int) -> int:
        xs = samples if count == len(samples) else samples[:count]

        def _step(acc: int, s: str) -> int:
            v = _parse_strict_int(s)
            return acc + (-1 if v is None else v)

        return reduce(_step, xs, 0)

    return _run
