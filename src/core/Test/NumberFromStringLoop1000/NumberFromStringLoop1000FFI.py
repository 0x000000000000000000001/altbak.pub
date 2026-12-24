# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import math
from typing import Callable


def _parse_num(s: str) -> float | None:
    if not s.strip():
        return None
    try:
        n = float(s)
    except ValueError:
        return None
    return n if math.isfinite(n) else None


def _make_sample(i: int) -> str:
    r = i % 4
    if r == 0:
        return f"{i % 97}.25"
    if r == 1:
        return f"-{(i % 53) + 1}.5"
    if r == 2:
        return f"{(i % 9) + 1}.5e2"
    return f"badnum{i}"


def makeAction(size: int) -> Callable[[int], int]:
    samples = tuple(_make_sample(i) for i in range(max(0, size)))

    def _run(count: int) -> int:
        xs = samples if count == len(samples) else samples[: max(0, count)]
        total = reduce(
            lambda acc, s: acc + (v if (v := _parse_num(s)) is not None else -1.0),
            xs,
            0.0,
        )
        return math.floor(total * 100.0)

    return _run
