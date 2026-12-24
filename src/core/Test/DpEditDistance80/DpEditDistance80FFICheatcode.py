# Imperative native Python implementation; preparation is outside the timed action.


def _edit_dist(x: list[int], y: list[int], m: int, buf0: list[int], buf1: list[int]) -> int:
    p0 = buf0
    p1 = buf1
    for j in range(m + 1):
        p0[j] = j
    for i in range(1, m + 1):
        p1[0] = i
        ca = x[i - 1]
        left = i
        for j in range(1, m + 1):
            diag = p0[j - 1]
            if ca == y[j - 1]:
                cost = diag
            else:
                up = p0[j]
                mn = diag if diag < up else up
                if left < mn:
                    mn = left
                cost = mn + 1
            p1[j] = cost
            left = cost
        p0, p1 = p1, p0
    return p0[m]


def makeAction(size: int):
    length = size if size > 0 else 0
    a = [97 + ((i * 5 + 7) % 13) for i in range(length)]
    b = [97 + ((i * 9 + 7) % 13) for i in range(length)]
    c = [97 + ((i * 11 + 7) % 13) for i in range(length)]

    def _run(count: int) -> int:
        k = 0 if count < 0 else (length if count > length else count)
        prev = [0] * (k + 1)
        curr = [0] * (k + 1)
        d1 = _edit_dist(a, b, k, prev, curr)
        d2 = _edit_dist(b, c, k, prev, curr)
        d3 = _edit_dist(a, c, k, prev, curr)
        return d1 * 10000 + d2 * 100 + d3

    return _run
