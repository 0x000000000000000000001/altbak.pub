# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def makeAction(size: int):
    words = tuple(f"word_{(i * 73 + 19) % 97}_{i}" for i in range(size))

    def _run(count: int) -> int:
        selected = words if count == len(words) else words[:count]
        ordered = sorted(selected)
        return reduce(
            lambda acc, item: acc + (1 + (item[0] % 3)) * (len(item[1]) * 17 + ord(item[1][5])),
            enumerate(ordered),
            0,
        )

    return _run
