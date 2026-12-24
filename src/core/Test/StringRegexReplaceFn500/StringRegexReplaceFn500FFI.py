# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import re


def makeAction(size: int):
    inputs = tuple(
        f"user_{i} sent msg_{(i * 17) % 99} with code_{(i * 31) % 500}"
        for i in range(size)
    )
    rx = re.compile(r"([a-z]+)_([0-9]+)")

    def _run(count: int) -> int:
        selected = inputs if count == len(inputs) else inputs[:count]
        return reduce(
            lambda acc, s: (
                acc + len(rx.sub(lambda m: f"[{m.group(1)}:{m.group(2)}]", s))
            ) % 1000003,
            selected,
            0,
        )

    return _run
