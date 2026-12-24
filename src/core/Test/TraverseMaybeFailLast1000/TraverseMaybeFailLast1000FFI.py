# FP-style native Python implementation; preparation is outside the timed action.

from dataclasses import dataclass
from functools import reduce
from typing import Any


@dataclass(frozen=True, slots=True)
class _Just:
    value: Any


def _weighted_checksum(values: list[int]) -> int:
    return reduce(
        lambda total, item: total + (1 + (item[0] % 2)) * item[1],
        enumerate(values),
        0,
    )


def _map_maybe(f, value: _Just | None) -> _Just | None:
    return None if value is None else _Just(f(value.value))


def _apply_maybe(f: _Just | None, value: _Just | None) -> _Just | None:
    return None if (f is None or value is None) else _Just(f.value(value.value))


# Preserve the Array Traversable split/concat structure and eager callbacks.
def _traverse_maybe(values: tuple[int, ...], callback) -> _Just | None:
    def go(bottom: int, top: int) -> _Just | None:
        span = top - bottom
        if span == 0:
            return _Just([])
        if span == 1:
            return _map_maybe(lambda a: [a], callback(values[bottom]))
        if span == 2:
            return _apply_maybe(
                _map_maybe(lambda a: lambda b: [a, b], callback(values[bottom])),
                callback(values[bottom + 1]),
            )
        if span == 3:
            return _apply_maybe(
                _apply_maybe(
                    _map_maybe(
                        lambda a: lambda b: lambda c: [a, b, c],
                        callback(values[bottom]),
                    ),
                    callback(values[bottom + 1]),
                ),
                callback(values[bottom + 2]),
            )
        pivot = bottom + (span // 4) * 2
        return _apply_maybe(
            _map_maybe(lambda xs: lambda ys: xs + ys, go(bottom, pivot)),
            go(pivot, top),
        )

    return go(0, len(values))


def makeAction(size: int):
    fixture = tuple(i + 1 for i in range(size))

    def _run(count: int) -> int:
        selected = fixture if count == len(fixture) else fixture[:count]
        rejected = count
        result = _traverse_maybe(
            selected,
            lambda value: None if value == rejected else _Just(value + 1),
        )
        return -1 if result is None else _weighted_checksum(result.value)

    return _run
