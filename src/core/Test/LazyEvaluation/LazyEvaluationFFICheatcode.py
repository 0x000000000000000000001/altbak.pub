# Imperative native Python implementation.


def runLazyEvaluationFFICheatcode(limit: int) -> int:
    n = int(limit) * 1000
    acc = 0
    for _ in range(n):
        acc += 1
    return acc
