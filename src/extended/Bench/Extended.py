_extended_result = ""


def consumeResult(expected: str, result: str) -> None:
    global _extended_result
    _extended_result = result
    if result != expected:
        raise RuntimeError(f"Unstable extended benchmark result: expected {expected!r}, got {result!r}")
