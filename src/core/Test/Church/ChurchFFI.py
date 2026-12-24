# FP-style native Python implementation.


def _zero_c(f):
    return lambda x: x


def _succ_c(n):
    return lambda f: lambda x: f(n(f)(x))


def _mul_c(m):
    return lambda n: lambda f: lambda x: m(n(f))(x)


def _from_int(n: int):
    if n == 0:
        return _zero_c
    return _succ_c(_from_int(n - 1))


def _to_int(n) -> int:
    return n(lambda x: x + 1)(0)


def _c10(n: int):
    return _from_int(n)


def _c100(n: int):
    return _mul_c(_c10(n))(_c10(n))


def _c10k(n: int):
    return _mul_c(_c100(n))(_c100(n))


def _c100k(n: int):
    return _mul_c(_c10k(n))(_c10(n))


def runChurchFFI(limit: int) -> int:
    return _to_int(_c100k(limit))
