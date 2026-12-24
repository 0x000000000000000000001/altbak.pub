# Imperative native Python implementation; preparation is outside the timed action.


def _calc5(a: int, b: int, c: int, d: int, e: int) -> int:
    return (a * 3 + b * 2 + c - d + e) % 1000003


def makeAction(size: int):
    _ = size

    def _run(count: int) -> int:
        acc = 1
        for i in range(count):
            acc = _calc5(acc, i + 1, i % 17, i % 7, (i % 13) + 1)
        return acc

    return _run
