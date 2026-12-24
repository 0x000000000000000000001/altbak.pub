# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    big = "Hello_World_0123_éàü_PureScript_" * size

    def _run(_count: int) -> int:
        n = len(big)
        codes = [0] * n
        for i, ch in enumerate(big):
            c = ord(ch)
            if 97 <= c <= 122:
                codes[i] = c - 32
            elif 65 <= c <= 90:
                codes[i] = c + 32
            elif 224 <= c <= 246:
                codes[i] = c - 32
            else:
                codes[i] = c
        h = 0
        for c in codes:
            h = (h * 31 + c) % 1000003
        return (h + n) % 1000003

    return _run
