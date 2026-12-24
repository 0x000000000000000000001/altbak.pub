# FP-style native Python implementation.


def _ack(m: int, n: int) -> int:
    if m == 0:
        return n + 1
    if m > 0 and n == 0:
        return _ack(m - 1, 1)
    return _ack(m - 1, _ack(m, n - 1))


def runAckermannFFI(limit: int) -> int:
    return _ack(limit, 4)
