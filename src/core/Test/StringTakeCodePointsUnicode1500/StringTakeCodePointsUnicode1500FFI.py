# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from itertools import islice


def _checksum(text: str) -> int:
    return reduce(lambda total, ch: total + ord(ch), text, 0)


def makeAction(size: int):
    unit = "a😀é"
    unit_len = len(unit)
    fixture = unit * size

    def _run(count: int) -> int:
        text = fixture if count == size else fixture[: count * unit_len]
        take = count + (count // 2)
        result = "".join(islice(text, take))
        return _checksum(result)

    return _run
