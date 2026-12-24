# Imperative native Python implementation.


def _ack(m: int, n: int) -> int:
    while m > 0:
        if n == 0:
            m -= 1
            n = 1
        else:
            n = _ack(m, n - 1)
            m -= 1
    return n + 1


def runAckermannFFICheatcode(limit: int) -> int:
    return _ack(limit, 4)
