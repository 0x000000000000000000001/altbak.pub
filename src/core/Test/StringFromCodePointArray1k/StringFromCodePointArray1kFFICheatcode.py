# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    sample = "a😀é" * size + "z"
    cps = [ord(ch) for ch in sample]

    def _run(_count: int) -> int:
        rebuilt = "".join(map(chr, cps))
        total = 0
        for ch in rebuilt:
            total += ord(ch)
        return total

    return _run
