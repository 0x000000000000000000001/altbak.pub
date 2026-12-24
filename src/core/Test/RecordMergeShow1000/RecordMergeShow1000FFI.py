# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
import json
from typing import Any, Callable


def _show_bool(v: bool) -> str:
    return "true" if v else "false"


def _show_rec(r: dict[str, Any]) -> str:
    return (
        "{ a: "
        + str(r["a"])
        + ", b: "
        + json.dumps(r["b"])
        + ", c: "
        + _show_bool(r["c"])
        + ", d: "
        + str(r["d"])
        + ", e: "
        + json.dumps(r["e"])
        + ", f: "
        + str(r["f"])
        + " }"
    )


def makeAction(_size: int) -> Callable[[int], int]:
    left: dict[str, Any] = {"a": 1, "b": "hello", "c": True}
    right: dict[str, Any] = {"d": 42, "e": "world", "f": 7}

    def _step(acc: int, i: int) -> int:
        merged = {**left, "a": left["a"] + i, **right, "f": right["f"] + i}
        return acc + len(_show_rec(merged))

    def _run(count: int) -> int:
        return reduce(_step, range(count), 0)

    return _run
