# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    xs = list(range(1, size + 1))

    def _run(count: int) -> int:
        out1 = [0] * count
        ok1 = True
        for i in range(count):
            v = xs[i]
            if v > 2000:
                ok1 = False
                break
            out1[i] = v * 3 + 1
        s1 = -1
        if ok1:
            s1 = 0
            for i in range(count):
                s1 = (s1 + out1[i]) % 1000003
        ok2 = True
        for i in range(count):
            if xs[i] > 950:
                ok2 = False
                break
        return s1 + (count if ok2 else 77)

    return _run
