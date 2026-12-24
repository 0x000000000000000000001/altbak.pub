# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Callable


def _show_num(x: float) -> str:
    s = str(x)
    return s + ".0" if "." not in s and "e" not in s and "E" not in s else s


def _make_num(i: int) -> float:
    r = i % 4
    if r == 0:
        return (i % 97) + 0.25
    if r == 1:
        return -((i % 53) + 1 + 0.5)
    if r == 2:
        return float((i % 89) + 1)
    return (i % 41) + 0.75


def makeAction(size: int) -> Callable[[int], int]:
    nums = tuple(_make_num(i) for i in range(max(0, size)))

    def _run(count: int) -> int:
        xs = nums if count == len(nums) else nums[: max(0, count)]
        return reduce(lambda acc, x: acc + len(_show_num(x)), xs, 0)

    return _run
