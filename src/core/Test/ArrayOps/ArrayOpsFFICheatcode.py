# Imperative native Python implementation.


def runArrayOpsFFICheatcode(limit: int) -> int:
    step = 1 if limit >= 1 else -1
    total = 0
    for i in range(1, limit + step, step):
        if (i & 1) == 0:
            total += i
    return total
