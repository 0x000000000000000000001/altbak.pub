# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(_size: int):
    def _run(count: int) -> int:
        st = 1
        ref = 7
        mul = 1103515245
        bias = 12345
        mask = 1048575
        for i in range(count):
            st = (st * mul + bias + i) & mask
            if (i & 3) == 0:
                ref = (ref + st) & mask
        return (st + ref) & mask

    return _run
