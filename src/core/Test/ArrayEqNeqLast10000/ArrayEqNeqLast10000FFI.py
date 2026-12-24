# FP-style native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    left = tuple(range(1, size + 1))
    right = tuple(range(1, size)) + (size + 1,) if size > 0 else ()

    def _run(count: int) -> int:
        l_slice = left if count == len(left) else left[:count]
        r_slice = right if count == len(right) else right[:count]
        return 1 if all(a == b for a, b in zip(l_slice, r_slice)) else 0

    return _run
