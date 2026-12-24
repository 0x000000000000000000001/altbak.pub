import time

_last_result = 0


def benchNow() -> float:
    return time.perf_counter_ns() / 1000.0


def opaque(a):
    return a


def formatNumber(n: float) -> str:
    return f"{n:.6f}"


def measureBatch(iterations: int, expected: int, act) -> float:
    global _last_result
    result = 0
    start = time.perf_counter_ns()
    for _ in range(iterations):
        result = act()
        _last_result = result
    elapsed = (time.perf_counter_ns() - start) / 1000.0
    if result != expected:
        raise RuntimeError(f"Unstable benchmark result: expected {expected}, got {result}")
    return elapsed / iterations
