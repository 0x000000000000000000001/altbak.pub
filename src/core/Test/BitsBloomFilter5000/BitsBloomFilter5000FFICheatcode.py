# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(_size: int):
    def _run(count: int) -> int:
        words = [0] * 512
        for i in range(count):
            k = i << 1
            p1 = ((k * 26543 + 17) ^ (k >> 4)) & 16383
            p2 = ((k * 15973 + 97) ^ (k >> 6)) & 16383
            p3 = ((k * 31337 + 53) ^ (k >> 3)) & 16383
            words[p1 >> 5] |= 1 << (p1 & 31)
            words[p2 >> 5] |= 1 << (p2 & 31)
            words[p3 >> 5] |= 1 << (p3 & 31)

        hits = 0
        limit = count << 1
        for i in range(limit):
            p1 = ((i * 26543 + 17) ^ (i >> 4)) & 16383
            if (words[p1 >> 5] & (1 << (p1 & 31))) == 0:
                continue
            p2 = ((i * 15973 + 97) ^ (i >> 6)) & 16383
            if (words[p2 >> 5] & (1 << (p2 & 31))) == 0:
                continue
            p3 = ((i * 31337 + 53) ^ (i >> 3)) & 16383
            if (words[p3 >> 5] & (1 << (p3 & 31))) != 0:
                hits += 1
        return hits

    return _run
