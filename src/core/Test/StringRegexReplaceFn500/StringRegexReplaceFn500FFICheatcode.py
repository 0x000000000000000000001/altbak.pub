# Imperative native Python implementation; preparation is outside the timed action.

import re


def makeAction(size: int):
    inputs = [
        f"user_{i} sent msg_{(i * 17) % 99} with code_{(i * 31) % 500}"
        for i in range(size)
    ]
    rx = re.compile(r"([a-z]+)_([0-9]+)")

    def _run(count: int) -> int:
        acc = 0
        for i in range(count):
            out = rx.sub(r"[\1:\2]", inputs[i])
            acc = (acc + len(out)) % 1000003
        return acc

    return _run
