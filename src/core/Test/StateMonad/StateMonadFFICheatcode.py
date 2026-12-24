# Imperative native Python implementation.


def runStateMonadFFICheatcode(limit: int) -> int:
    n = int(limit) * 20
    state = 0
    for _ in range(n):
        state += 1
    return state
