# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    samples = [""] * size
    for i in range(size):
        r = i & 3
        if r == 0:
            samples[i] = str(i * 13 + 7)
        elif r == 1:
            samples[i] = str(-(i * 7 + 3))
        elif r == 2:
            samples[i] = f"notanint{i}"
        else:
            samples[i] = str(i * 5 + 11)

    def _run(count: int) -> int:
        acc = 0
        for i in range(count):
            s = samples[i]
            n = len(s)
            j = 0
            neg = False
            if n > 0 and s[0] == "-":
                neg = True
                j = 1
            ok = j < n
            val = 0
            while j < n:
                d = ord(s[j]) - 48
                if d < 0 or d > 9:
                    ok = False
                    break
                val = val * 10 + d
                j += 1
            if ok:
                signed = -val if neg else val
                if -2147483648 <= signed <= 2147483647:
                    acc += signed
                else:
                    acc -= 1
            else:
                acc -= 1
        return acc

    return _run
