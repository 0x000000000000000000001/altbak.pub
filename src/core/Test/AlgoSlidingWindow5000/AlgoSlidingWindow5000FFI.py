# FP-style native Python implementation; preparation is outside the timed action.

MOD = 1000003


def _pop_back(xs: tuple[int, ...], hd: int, tl: int, v: int, deq: list[int]) -> int:
    while tl > hd and xs[deq[tl - 1]] <= v:
        tl -= 1
    return tl


def _sw_step(k: int, n: int, xs: tuple[int, ...], deq: list[int], st: tuple[int, int, int, int]):
    i, hd, tl, acc = st
    if i >= n:
        return True, acc
    v = xs[i]
    hd1 = hd + 1 if (hd < tl and deq[hd] <= i - k) else hd
    tl1 = _pop_back(xs, hd1, tl, v, deq)
    deq[tl1] = i
    tl2 = tl1 + 1
    acc1 = (acc + xs[deq[hd1]]) % MOD if i >= k - 1 else acc
    return False, (i + 1, hd1, tl2, acc1)


def _sliding_window_max(k: int, xs: tuple[int, ...]) -> int:
    n = len(xs)
    deq = [0] * n
    st = (0, 0, 0, 0)
    while True:
        done, res = _sw_step(k, n, xs, deq, st)
        if done:
            return res
        st = res


def _pop_loop(heights: tuple[int, ...], i: int, h: int, sp: int, best: int, stk: list[int]) -> tuple[int, int]:
    while sp > 0:
        top_idx = stk[sp - 1]
        top_h = heights[top_idx]
        if top_h > h:
            sp -= 1
            width = i if sp == 0 else i - stk[sp - 1] - 1
            area = top_h * width
            if area > best:
                best = area
        else:
            break
    return sp, best


def _lr_step(n: int, heights: tuple[int, ...], stk: list[int], st: tuple[int, int, int]):
    i, sp, best = st
    if i > n:
        return True, best
    h = heights[i] if i < n else 0
    sp1, best1 = _pop_loop(heights, i, h, sp, best, stk)
    stk[sp1] = i
    return False, (i + 1, sp1 + 1, best1)


def _largest_rect(heights: tuple[int, ...]) -> int:
    n = len(heights)
    stk = [0] * (n + 1)
    st = (0, 0, 0)
    while True:
        done, res = _lr_step(n, heights, stk, st)
        if done:
            return res
        st = res


def makeAction(size: int):
    xs = tuple(1 + ((i * 73 + 19) % 1000) for i in range(size))

    def _run(count: int) -> int:
        arr = xs if count == len(xs) else xs[:count]
        s1 = _sliding_window_max(64, arr)
        s2 = _largest_rect(arr)
        return (s1 + s2) % MOD

    return _run
