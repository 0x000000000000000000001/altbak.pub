# Imperative native Python implementation; preparation is outside the timed action.


def _mk_key(i: int) -> int:
    return (i * 7919 + 104729) % 100003


def makeAction(size: int):
    keys = [0] * size
    vals = [0] * size
    queries = [0] * size
    del_count = size >> 2
    deletes = [0] * del_count
    for i in range(size):
        k = _mk_key(i)
        keys[i] = k
        vals[i] = i + 1
        queries[i] = k if i % 2 == 0 else _mk_key(i + size)
    for i in range(del_count):
        deletes[i] = _mk_key(i * 4)

    def _run(_count: int) -> int:
        m: dict[int, int] = {}
        for i in range(size):
            m[keys[i]] = vals[i]
        lsum = 0
        for i in range(size):
            v = m.get(queries[i])
            if v is not None:
                lsum += v
        for i in range(del_count):
            m.pop(deletes[i], None)
        rsum = 0
        for v in m.values():
            rsum += v
        return lsum + rsum + len(m)

    return _run
