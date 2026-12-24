# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _code_unit_length(value: str) -> int:
    return reduce(lambda acc, ch: acc + (2 if ord(ch) > 0xFFFF else 1), value, 0)


def makeAction(size: int):
    unit = "a😀é"
    unit_len = len(unit)
    fixture = unit * size

    def _run(count: int) -> int:
        text = fixture if count == size else fixture[: count * unit_len]
        return _code_unit_length(text)

    return _run
