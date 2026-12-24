# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    n = size if size > 0 else 0
    txts: list[bytes] = []
    pats: list[bytes] = []
    for s in range(n):
        txts.append(bytes(2 + ((i * 3 + s) % 4) for i in range(100)))
        p = bytearray(66)
        for j in range(66):
            if j == 65 or j % 11 == 0:
                p[j] = 0
            elif j % 7 == 0:
                p[j] = 1
            else:
                extra = 1 if (s % 3 == 0 and j == 50) else 0
                p[j] = 2 + ((j * 3 + s + extra) % 4)
        pats.append(bytes(p))

    def _run(count: int) -> int:
        k = 0 if count < 0 else (n if count > n else count)
        acc = 0
        zeros = bytes(67)
        prev = bytearray(67)
        curr = bytearray(67)
        for s in range(k):
            t = txts[s]
            p = pats[s]
            prev[:] = zeros
            curr[:] = zeros
            prev[0] = 1
            j = 1
            while j <= 66 and p[j - 1] == 0:
                prev[j] = 1
                j += 1
            for i in range(1, 101):
                curr[0] = 0
                tc = t[i - 1]
                left = 0
                for j in range(1, 67):
                    pc = p[j - 1]
                    if pc == 0:
                        ok = prev[j] | left
                    elif pc == 1 or pc == tc:
                        ok = prev[j - 1]
                    else:
                        ok = 0
                    curr[j] = ok
                    left = ok
                prev, curr = curr, prev
            acc = acc * 2 + (1 if prev[66] else 0)
        return acc

    return _run
