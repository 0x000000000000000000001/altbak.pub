# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce

MOD = 1000003


def _splice(arr: list[int], start: int, delete_count: int, items: list[int]) -> None:
    n = len(arr)
    if start < 0:
        idx = n + start
        if idx < 0:
            idx = 0
    elif start > n:
        idx = n
    else:
        idx = start
    dc = 0 if delete_count < 0 else delete_count
    arr[idx : idx + dc] = items


def makeAction(size: int):
    xs = tuple((i * 79 + 17) % 5000 for i in range(size))

    def _run(count: int) -> int:
        st = list(xs if count == len(xs) else xs[:count])
        for i in range(50):
            idx = i * 50
            _splice(st, idx, 2, [idx + 1, idx + 2, idx + 3])
        _splice(st, -5, 2, [999, 998])
        _splice(st, 999999, 5, [777])
        for i in range(500):
            st[i * 7] = (i * 53 + 11) % 1000
        st.append(42)
        ordered = sorted(st)
        return reduce(lambda acc, x: (acc * 3 + x) % MOD, ordered, 0)

    return _run
