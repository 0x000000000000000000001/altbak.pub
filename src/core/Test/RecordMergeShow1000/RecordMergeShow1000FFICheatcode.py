# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    la = 1
    lb = "hello"
    lc = "true"
    rd = 42
    re = "world"
    rf = 7

    def _run(count: int) -> int:
        acc = 0
        for i in range(count):
            m = {"a": la + i, "b": lb, "c": lc, "d": rd, "e": re, "f": rf + i}
            s = f'{{ a: {m["a"]}, b: "{m["b"]}", c: {m["c"]}, d: {m["d"]}, e: "{m["e"]}", f: {m["f"]} }}'
            acc += len(s)
        return acc

    return _run
