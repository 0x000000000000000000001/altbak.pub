# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def _eval_cell(idx: int, vals: list[int], done: bytearray) -> int:
    if done[idx]:
        return vals[idx]
    if idx < 20:
        v = 3 + ((idx * 11 + 5) % 47)
    else:
        m = idx % 5
        if m == 0:
            a = _eval_cell(idx - 1, vals, done)
            b = (_eval_cell(idx - 7, vals, done) * 3) % MOD
            v = (a + b) % MOD
        elif m == 1:
            lo = idx - 8 if idx > 8 else 0
            s = 0
            for k in range(lo, idx):
                s = (s + _eval_cell(k, vals, done)) % MOD
            v = s
        elif m == 2:
            c = _eval_cell(idx - 3, vals, done)
            if (c & 1) == 0:
                v = (_eval_cell(idx - 2, vals, done) + 11) % MOD
            else:
                v = (_eval_cell(idx - 5, vals, done) * 2) % MOD
        elif m == 3:
            a = _eval_cell((idx * 3) % idx, vals, done)
            b = (_eval_cell(idx - 1, vals, done) + 1) % MOD
            v = (a * b) % MOD
        else:
            lo = idx - 5 if idx > 5 else 0
            s = 0
            for k in range(lo, idx):
                s = (s + _eval_cell(k, vals, done)) % MOD
            v = (s + _eval_cell(idx - 9, vals, done)) % MOD
    vals[idx] = v
    done[idx] = 1
    return v


def makeAction(_size: int):
    def _run(count: int) -> int:
        vals = [0] * count
        done = bytearray(count)
        acc = 0
        for i in range(count):
            acc = (acc * 7 + _eval_cell(i, vals, done)) % MOD
        return acc

    return _run
