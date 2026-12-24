# FP-style native Python implementation (two-list functional queue);
# preparation is outside the timed action.


def _rev_list(xs):
    out = None
    cur = xs
    while cur is not None:
        h, cur = cur
        out = (h, out)
    return out


def makeAction(size: int):
    n = int(size)
    graph = {u: ((u * 3 + 1) % n, (u * 7 + 5) % n, (u + 13) % n) for u in range(n)}

    def _run(_count: int) -> int:
        visited = {0}
        front = None
        back = ((0, 0), None)
        acc = 0
        while True:
            if front is None:
                if back is None:
                    break
                front = _rev_list(back)
                back = None
            (node, depth), front = front
            for nxt in graph.get(node, ()):
                if nxt not in visited:
                    visited.add(nxt)
                    back = ((nxt, depth + 1), back)
            acc = (acc + node * 17 + depth * 31) % 1000003
        return acc

    return _run
