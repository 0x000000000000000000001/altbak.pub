# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(_size: int):
    def _run(count: int) -> int:
        a = 1
        b = 2
        for i in range(count):
            if a < 0:
                return -1
            na = (a + b + i) % 1000003
            nb = (b * 3 + a + 1) % 1000003
            a = na
            b = nb
        return (a * 7 + b * 13) % 1000003

    return _run
