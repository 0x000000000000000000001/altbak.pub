# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    xs = [0] * size
    for i in range(size):
        a = ((int(float(i) * -1640531535.0) + 0x80000000) & 0xFFFFFFFF) - 0x80000000
        b = ((i * 31 + 17 + 0x80000000) & 0xFFFFFFFF) - 0x80000000
        xs[i] = (((a ^ b) + 0x80000000) & 0xFFFFFFFF) - 0x80000000

    def _run(count: int) -> int:
        h = -2128831035
        for i in range(count):
            h1 = ((int(float(h ^ xs[i]) * 16777619.0) + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            h2 = ((((h1 << 13) | ((h1 & 0xFFFFFFFF) >> 19)) + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            t0 = ((int(float(h2) * 5.0) + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            t1 = ((t0 + 386429219 + 0x80000000) & 0xFFFFFFFF) - 0x80000000
            h = (((t1 ^ ((h2 & 0xFFFFFFFF) >> 16)) + 0x80000000) & 0xFFFFFFFF) - 0x80000000
        return h & 2147483647

    return _run
