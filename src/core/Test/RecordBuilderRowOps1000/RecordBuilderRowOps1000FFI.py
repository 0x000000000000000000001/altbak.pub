# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce
from typing import Any, Callable


def _insert_field(rec: dict[str, Any], key: str, val: Any) -> dict[str, Any]:
    return {**rec, key: val}


def _delete_field(rec: dict[str, Any], key: str) -> dict[str, Any]:
    return {k: v for k, v in rec.items() if k != key}


def _rename_field(rec: dict[str, Any], old_key: str, new_key: str) -> dict[str, Any]:
    return {(new_key if k == old_key else k): v for k, v in rec.items()}


def _modify_field(rec: dict[str, Any], key: str, f: Callable[[Any], Any]) -> dict[str, Any]:
    return {**rec, key: f(rec[key])}


def makeAction(_size: int) -> Callable[[int], int]:
    base: dict[str, Any] = {"a": 10, "b": "alpha", "c": 99, "d": True}

    def _step(acc: int, i: int) -> int:
        r = _insert_field(base, "tag", "v1")
        r = _delete_field(r, "d")
        r = _rename_field(r, "c", "count")
        r = _modify_field(r, "a", lambda x: x + i)
        r = _insert_field(r, "extra", i * 3 + 1)
        exp = {"a": base["a"] + i, "b": base["b"], "count": base["c"], "extra": i * 3 + 1, "tag": "v1"}
        eq = 1 if r == exp else 0
        return (acc + r["a"] + r["extra"] + eq) % 1000003

    def _run(count: int) -> int:
        return reduce(_step, range(count), 0)

    return _run
