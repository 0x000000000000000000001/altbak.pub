# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(_size: int):
    def _run(count: int) -> int:
        st = 17
        em = 0
        for x in range(count):
            st = (st + x * 3 + 7) % MOD
            if (x & 3) == 0:
                em = (em * 31 + st) % MOD
        return (st * 7 + em) % MOD

    return _run
