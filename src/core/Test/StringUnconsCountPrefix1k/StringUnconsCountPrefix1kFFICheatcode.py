# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    fixture = "alpha123 + beta_45 = gamma9; " * size

    def _run(_count: int) -> int:
        pos = 0
        idx = 0
        acc = 0
        n = len(fixture)
        while pos < n:
            code = ord(fixture[pos])
            pos += 1
            if (
                (97 <= code <= 122)
                or (65 <= code <= 90)
                or (48 <= code <= 57)
                or code == 95
            ):
                start = pos
                while pos < n:
                    c = ord(fixture[pos])
                    if (
                        (97 <= c <= 122)
                        or (65 <= c <= 90)
                        or (48 <= c <= 57)
                        or c == 95
                    ):
                        pos += 1
                    else:
                        break
                acc += (1 + (pos - start)) * (1 + (idx % 3)) + code
            else:
                acc += code
            idx += 1
        return acc

    return _run
