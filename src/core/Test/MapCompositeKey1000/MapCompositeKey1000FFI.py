# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce


def _tally(acc: dict[tuple[int, str], int], k: tuple[int, str]) -> dict[tuple[int, str], int]:
    acc[k] = acc.get(k, 0) + 1
    return acc


def makeAction(size: int):
    keys = tuple(((i * 19) % 97, f"tag_{i % 29}") for i in range(size))

    def _run(count: int) -> int:
        xs = keys if count == len(keys) else keys[:count]
        counts = reduce(_tally, xs, {})
        del_candidates = frozenset(xs[:200])
        filtered = {
            k: v
            for k, v in counts.items()
            if not (k in del_candidates and v % 3 == 0)
        }
        hit_sum = reduce(lambda acc, k: acc + filtered.get(k, 0), xs, 0)
        fold_sum = reduce(
            lambda acc, kv: (acc + kv[0][0] * 7 + kv[1]) % 1000003,
            filtered.items(),
            0,
        )
        return (hit_sum + fold_sum) % 1000003

    return _run
