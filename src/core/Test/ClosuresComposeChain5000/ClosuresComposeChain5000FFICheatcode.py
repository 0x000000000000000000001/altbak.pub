# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    sa = [(i * 7 + 3) % 19 + 1 for i in range(size)]
    sb = [(i * 13 + 5) % 97 for i in range(size)]
    sc = [(i * 29 + 11) % 251 for i in range(size)]

    def _run(count: int) -> int:
        acc = 7
        for k in range(10, 0, -1):
            x = acc + k
            for i in range(count):
                x = ((x * sa[i] + sb[i]) ^ sc[i]) & 1048575
            acc = (acc + x) % MOD
        return acc

    return _run
