# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    n0 = int(size) if size > 0 else 0
    total_events = n0 * 2
    ex = [0] * total_events
    ey1 = [0] * total_events
    ey2 = [0] * total_events
    ed = [0] * total_events
    k = 0
    for i in range(n0):
        x1 = (i * 37 + 11) % 420
        y1 = (i * 53 + 7) % 420
        w = 10 + ((i * 19 + 3) % 70)
        h = 10 + ((i * 23 + 5) % 70)
        y2 = y1 + h

        ex[k] = x1
        ey1[k] = y1
        ey2[k] = y2
        ed[k] = 1
        k += 1

        ex[k] = x1 + w
        ey1[k] = y1
        ey2[k] = y2
        ed[k] = -1
        k += 1

    def _run(count: int) -> int:
        m = 0 if count <= 0 else int(count) * 2
        if m > total_events:
            m = total_events
        order = [(ex[i] << 20) | i for i in range(m)] if m <= 0x100000 else [(ex[i] << 32) | i for i in range(m)]
        mask = 0xFFFFF if m <= 0x100000 else 0xFFFFFFFF
        order.sort()

        cover = [0] * 500
        prev_x = 0
        active = 0
        area = 0
        for packed in order:
            idx = packed & mask
            x = ex[idx]
            area = (area + (x - prev_x) * active) % 1000003
            d = ed[idx]
            y_end = ey2[idx]
            for y in range(ey1[idx], y_end):
                c = cover[y]
                c2 = c + d
                cover[y] = c2
                if c == 0 and c2 > 0:
                    active += 1
                elif c > 0 and c2 == 0:
                    active -= 1
            prev_x = x
        return area

    return _run
