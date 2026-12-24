# Imperative native Python implementation.


def runListOpsFFICheatcode(limit: int) -> int:
    n = int(limit)
    total = 0
    for i in range(1, n + 1):
        if i % 2 == 0:
            total += i
    return total
