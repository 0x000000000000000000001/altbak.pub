# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    xs = [(i * 23 + 7) % 997 for i in range(size)]

    def _run(count: int) -> int:
        ref = 0
        for i in range(count):
            ref = (ref + i * 3) % 1000003
        for i in range(count):
            ref = (ref + xs[i]) % 1000003
        e_res = 0
        for i in range(count):
            v = xs[i]
            if v < 0:
                e_res = -1
                break
            e_res = (e_res + v * 5) % 1000003
        eff_res = 0
        r17 = ref % 17
        for i in range(count):
            eff_res = (eff_res + xs[i] + r17) % 1000003
        return (e_res + eff_res + ref) % 1000003

    return _run
