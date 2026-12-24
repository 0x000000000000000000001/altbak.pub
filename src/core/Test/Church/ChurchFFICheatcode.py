# Imperative native Python implementation.


def runChurchFFICheatcode(limit: int) -> int:
    n = limit ** 5
    acc = 0
    for _ in range(n):
        acc += 1
    return acc
