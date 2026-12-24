# Imperative native Python implementation; preparation is outside the timed action.

from collections import deque

MOD = 1000003


def makeAction(size: int):
    n0 = size if size > 0 else 0
    xs = [1 + ((i * 73 + 19) % 1000) for i in range(n0)]

    def _run(count: int) -> int:
        lim = 0 if count < 0 else (n0 if count > n0 else count)
        deq: deque[int] = deque()
        s1 = 0
        for i in range(lim):
            v = xs[i]
            if deq and deq[0] <= i - 64:
                deq.popleft()
            while deq and xs[deq[-1]] <= v:
                deq.pop()
            deq.append(i)
            if i >= 63:
                s1 = (s1 + xs[deq[0]]) % MOD

        stk: list[int] = []
        best = 0
        for i in range(lim + 1):
            h = xs[i] if i < lim else 0
            while stk and xs[stk[-1]] > h:
                th = xs[stk.pop()]
                width = i - stk[-1] - 1 if stk else i
                area = th * width
                if area > best:
                    best = area
            stk.append(i)
        return (s1 + best) % MOD

    return _run
