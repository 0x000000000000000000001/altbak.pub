# Imperative native Python implementation (bytearray Sieve of Eratosthenes).


def runPrimesFFICheatcode(limit: int) -> int:
    n = int(limit)
    if n < 2:
        return 0
    sieve = bytearray(b"\x01") * (n + 1)
    p = 2
    while p * p <= n:
        if sieve[p]:
            for i in range(p * p, n + 1, p):
                sieve[i] = 0
        p += 1
    total = 0
    for p in range(2, n + 1):
        if sieve[p]:
            total += p
    return total
