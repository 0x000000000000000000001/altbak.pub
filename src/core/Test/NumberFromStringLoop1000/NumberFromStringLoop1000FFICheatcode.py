# Imperative native Python implementation; preparation is outside the timed action.

import math
from typing import Callable


def makeAction(size: int) -> Callable[[int], int]:
    n0 = size if size > 0 else 0
    samples = [""] * n0
    for i in range(n0):
        r = i & 3
        if r == 0:
            samples[i] = f"{i % 97}.25"
        elif r == 1:
            samples[i] = f"-{(i % 53) + 1}.5"
        elif r == 2:
            samples[i] = f"{(i % 9) + 1}.5e2"
        else:
            samples[i] = f"badnum{i}"

    def _run(count: int) -> int:
        isfinite = math.isfinite
        total = 0.0
        for i in range(count):
            try:
                v = float(samples[i])
                total += v if isfinite(v) else -1.0
            except ValueError:
                total += -1.0
        return math.floor(total * 100.0)

    return _run
