# FP-style native Python implementation (merge sort and persistent segment tree);
# preparation is outside the timed action.

from functools import reduce
from typing import NamedTuple


class _Event(NamedTuple):
    x: int
    y1: int
    y2: int
    delta: int


def _merge_sort(xs: tuple[_Event, ...]) -> tuple[_Event, ...]:
    n = len(xs)
    if n <= 1:
        return xs
    mid = n >> 1
    left = _merge_sort(xs[:mid])
    right = _merge_sort(xs[mid:])
    out: list[_Event] = []
    i = 0
    j = 0
    nl = len(left)
    nr = len(right)
    while i < nl and j < nr:
        if left[i].x <= right[j].x:
            out.append(left[i])
            i += 1
        else:
            out.append(right[j])
            j += 1
    if i < nl:
        out.extend(left[i:])
    if j < nr:
        out.extend(right[j:])
    return tuple(out)


def _seg_update(node, lo: int, hi: int, y1: int, y2: int, delta: int):
    if y2 <= lo or hi <= y1:
        return node
    if node is None:
        cnt = 0
        l = None
        r = None
    else:
        cnt = node[0]
        l = node[2]
        r = node[3]
    if y1 <= lo and hi <= y2:
        cnt += delta
    else:
        mid = (lo + hi) >> 1
        l = _seg_update(l, lo, mid, y1, y2, delta)
        r = _seg_update(r, mid, hi, y1, y2, delta)
    if cnt > 0:
        length = hi - lo
    elif hi - lo == 1:
        length = 0
    else:
        length = (0 if l is None else l[1]) + (0 if r is None else r[1])
    if cnt == 0 and length == 0 and l is None and r is None:
        return None
    return (cnt, length, l, r)


def makeAction(size: int):
    n0 = int(size) if size > 0 else 0
    evs: list[_Event] = []
    for i in range(n0):
        x1 = (i * 37 + 11) % 420
        y1 = (i * 53 + 7) % 420
        w = 10 + ((i * 19 + 3) % 70)
        h = 10 + ((i * 23 + 5) % 70)
        evs.append(_Event(x1, y1, y1 + h, 1))
        evs.append(_Event(x1 + w, y1, y1 + h, -1))
    events = tuple(evs)

    def _step(cur, ev: _Event):
        prev_x, area, tree = cur
        active = 0 if tree is None else tree[1]
        next_area = (area + (ev.x - prev_x) * active) % 1000003
        next_tree = _seg_update(tree, 0, 500, ev.y1, ev.y2, ev.delta)
        return (ev.x, next_area, next_tree)

    def _run(count: int) -> int:
        total = len(events)
        m = 0 if count <= 0 else int(count) * 2
        if m > total:
            m = total
        cur = events if m == total else events[:m]
        sorted_evs = _merge_sort(cur)
        _, area, _ = reduce(_step, sorted_evs, (0, 0, None))
        return area

    return _run
