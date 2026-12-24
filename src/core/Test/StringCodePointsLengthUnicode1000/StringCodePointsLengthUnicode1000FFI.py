# FP-style native Python implementation; preparation is outside the timed action.


def _to_code_point_tuple(value: str) -> tuple[int, ...]:
    return tuple(ord(ch) for ch in value)


def makeAction(size: int):
    unit = "a😀é"
    unit_len = len(unit)
    fixture = unit * size

    def _run(count: int) -> int:
        text = fixture if count == size else fixture[: count * unit_len]
        return len(_to_code_point_tuple(text))

    return _run
