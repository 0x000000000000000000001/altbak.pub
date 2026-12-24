# FP-style native Python implementation.


def _fib(n: int) -> int:
    if n <= 0:
        return 0
    if n == 1:
        return 1
    return _fib(n - 1) + _fib(n - 2)


def runFibFFI(limit: int) -> int:
    return _fib(int(limit))
