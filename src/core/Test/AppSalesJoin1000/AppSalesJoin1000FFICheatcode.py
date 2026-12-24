# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    p_id = [0] * 100
    p_cat = [0] * 100
    p_price = [0] * 100
    p_margin = [0] * 100
    for i in range(100):
        cost = 20 + ((i * 19 + 5) % 180)
        price = cost + 10 + ((i * 13) % 90)
        p_id[i] = i
        p_cat[i] = i % 10
        p_price[i] = price
        p_margin[i] = price - cost

    s_prod_id = [(i * 37 + 11) % 120 for i in range(size)]
    s_region = [(i * 7 + 3) & 7 for i in range(size)]
    s_qty = [1 + ((i * 5) % 12) for i in range(size)]

    def _run(count: int) -> int:
        prod_map = {p_id[i]: i for i in range(100)}
        group_map: dict[int, list[int]] = {}
        groups: list[list[int]] = []

        for i in range(count):
            pi = prod_map.get(s_prod_id[i])
            if pi is None:
                continue
            reg = s_region[i]
            cat = p_cat[pi]
            gk = (reg << 16) | cat
            q = s_qty[i]
            rev = q * p_price[pi]
            prof = q * p_margin[pi]
            g = group_map.get(gk)
            if g is not None:
                g[2] += rev
                g[3] += prof
                g[4] += q
            else:
                ng = [reg, cat, rev, prof, q]
                group_map[gk] = ng
                groups.append(ng)

        groups.sort(key=lambda g: (-g[3], g[0], g[1]))
        acc = 0
        for g in groups:
            acc = (acc * 31 + g[2] + g[3] * 3 + g[4]) % MOD
        return acc

    return _run
