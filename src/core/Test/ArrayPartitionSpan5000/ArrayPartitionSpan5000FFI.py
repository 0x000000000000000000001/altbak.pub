# FP-style native Python implementation; preparation is outside the timed action.

from functools import reduce

MOD = 1000003


def makeAction(size: int):
    xs = tuple((i * 41 + 7) % 5000 for i in range(size))

    def _run(count: int) -> int:
        seq = xs if count == len(xs) else xs[:count]
        yes = tuple(x for x in seq if x % 3 == 0)
        no = tuple(x for x in seq if x % 3 != 0)
        indexed = tuple((x + i * 2) % MOD for i, x in enumerate(yes))
        split = 0
        n_no = len(no)
        while split < n_no and no[split] < 4500:
            split += 1
        rev = no[:split][::-1]
        s1 = reduce(lambda a, b: (a + b) % MOD, indexed, 0)
        s2 = reduce(lambda a, b: (a + b) % MOD, rev, 0)
        return (s1 + s2 + (n_no - split)) % MOD

    return _run
