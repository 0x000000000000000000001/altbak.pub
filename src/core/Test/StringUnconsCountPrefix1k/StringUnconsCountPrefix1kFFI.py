# FP-style native Python implementation; preparation is outside the timed action.


def _is_ident(code: int) -> bool:
    return (
        (97 <= code <= 122)
        or (65 <= code <= 90)
        or (48 <= code <= 57)
        or code == 95
    )


def _count_prefix(text: str) -> int:
    i = 0
    n = len(text)
    while i < n and _is_ident(ord(text[i])):
        i += 1
    return i


def makeAction(size: int):
    fixture = "alpha123 + beta_45 = gamma9; " * size

    def _run(_count: int) -> int:
        rem = fixture
        idx = 0
        acc = 0
        while rem:
            code = ord(rem[0])
            tail = rem[1:]
            if _is_ident(code):
                rest_len = _count_prefix(tail)
                acc += (1 + rest_len) * (1 + (idx % 3)) + code
                rem = tail[rest_len:]
            else:
                acc += code
                rem = tail
            idx += 1
        return acc

    return _run
