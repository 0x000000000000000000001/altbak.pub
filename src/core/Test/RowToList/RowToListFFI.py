# FP-style native Python implementation (RowToList dictionary dispatch).

from typing import Any, Callable, NamedTuple


class RowListDict(NamedTuple):
    keys_impl: Callable[[Any], int]


_DICT_NIL = RowListDict(keys_impl=lambda _proxy: 0)


def _dict_cons(dict_tail: RowListDict) -> RowListDict:
    return RowListDict(keys_impl=lambda _proxy: 1 + dict_tail.keys_impl(None))


def _keys(dictionary: RowListDict, _record: dict[str, Any]) -> int:
    return dictionary.keys_impl(None)


def runRowToListFFI(_limit: int) -> int:
    rec: dict[str, Any] = {"a": 1, "b": "two", "c": True, "d": 4.0, "e": "five"}
    dictionary = _dict_cons(_dict_cons(_dict_cons(_dict_cons(_dict_cons(_DICT_NIL)))))
    return _keys(dictionary, rec)
