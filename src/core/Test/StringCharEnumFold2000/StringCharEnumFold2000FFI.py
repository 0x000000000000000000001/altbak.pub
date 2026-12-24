# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _transform_code(code: int) -> int:
    if 97 <= code <= 122:
        return code - 32
    if 65 <= code <= 90:
        return code + 32
    if 224 <= code <= 246:
        return code - 32
    return code


def makeAction(size: int):
    big = "Hello_World_0123_éàü_PureScript_" * size

    def _run(_count: int) -> int:
        rebuilt = "".join(map(lambda c: chr(_transform_code(ord(c))), big))
        h = reduce(lambda acc, c: (acc * 31 + ord(c)) % 1000003, rebuilt, 0)
        return (h + len(rebuilt)) % 1000003

    return _run
