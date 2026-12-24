# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _make_delta(i: int) -> tuple[tuple[str, int], ...]:
    k1 = f"sym_{(i * 11 + 3) % 503}"
    v1 = (i % 17) + 1
    k2 = f"sym_{(i * 7 + 1) % 503}"
    v2 = (i % 13) + 1
    return ((k2, v2),) if k1 == k2 else ((k1, v1), (k2, v2))


def _merge_delta(acc: dict[str, int], delta: tuple[tuple[str, int], ...]) -> dict[str, int]:
    for k, v in delta:
        acc[k] = acc.get(k, 0) + v
    return acc


def makeAction(size: int):
    deltas = tuple(_make_delta(i) for i in range(size))

    def _run(count: int) -> int:
        xs = deltas if count == len(deltas) else deltas[:count]
        merged = reduce(_merge_delta, xs, {})
        total = reduce(lambda acc, v: (acc + v) % 1000000007, merged.values(), 0)
        return total + len(merged)

    return _run
