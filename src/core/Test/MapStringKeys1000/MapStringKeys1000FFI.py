# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _add_pair(acc: dict[str, int], kv: tuple[str, int]) -> dict[str, int]:
    k, v = kv
    acc[k] = acc.get(k, 0) + v
    return acc


def makeAction(size: int):
    _ = size
    pa = tuple((f"key_{(i * 37) % 500}", i + 1) for i in range(500))
    pb = tuple((f"key_{250 + ((i * 41) % 500)}", i * 2 + 3) for i in range(500))
    qs = tuple(f"key_{(i * 53) % 800}" for i in range(1000))

    def _run(_count: int) -> int:
        ma = reduce(_add_pair, pa, {})
        mb = reduce(_add_pair, pb, {})
        merged = reduce(_add_pair, mb.items(), dict(ma))
        filtered = {k: v for k, v in merged.items() if len(k) >= 5 and v % 2 == 1}
        hit_sum = reduce(lambda acc, k: acc + filtered.get(k, 0), qs, 0)
        fold_sum = reduce(
            lambda acc, kv: (acc + len(kv[0]) + kv[1]) % 1000003,
            filtered.items(),
            0,
        )
        return (hit_sum + fold_sum) % 1000003

    return _run
