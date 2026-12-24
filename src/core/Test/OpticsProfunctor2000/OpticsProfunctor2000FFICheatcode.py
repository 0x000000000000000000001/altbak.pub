# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    init_bases = [50 + (j + 1) * 17 for j in range(6)]
    init_taxes = [((j + 1) * 7 + 3) % 41 for j in range(6)]
    init_qtys = [((j + 1) % 5) + 1 for j in range(6)]
    init_region = 7
    init_priority = 3
    init_has_primary = True
    init_primary_base = 50
    init_primary_disc_tag = 2
    init_primary_disc_val = 10

    def _run(n: int) -> int:
        bases = init_bases.copy()
        taxes = init_taxes.copy()
        qtys = init_qtys
        region = init_region
        priority = init_priority
        has_primary = init_has_primary
        p_base_val = init_primary_base
        p_disc_tag = init_primary_disc_tag
        p_disc_val = init_primary_disc_val
        tmp_tax = [0] * 6
        acc = 0

        for i in range(n):
            priority = (priority + i * 3 + 1) % 1009
            region = (priority + i) % 97
            if has_primary:
                p_base_val = (p_base_val + region + 7) % 1000003
                if p_disc_tag == 2:
                    p_disc_val = (p_disc_val + 5) % 251
            flat_val = p_disc_val if (has_primary and p_disc_tag == 2) else 0
            for j in range(6):
                bases[j] = (bases[j] + flat_val + 1) % 1000003
            ok = True
            check_fail = (i & 15) == 15
            for j in range(6):
                t = taxes[j]
                if check_fail and t % 5 == 0:
                    ok = False
                    break
                tmp_tax[j] = (t + 1) % 503
            if ok:
                for j in range(6):
                    taxes[j] = tmp_tax[j]
            base_sum = 0
            qty_sum = 0
            for j in range(6):
                base_sum += bases[j]
                qty_sum += qtys[j]
            p_base = p_base_val if has_primary else 0
            acc = (acc + base_sum + qty_sum * 3 + p_base + priority + flat_val) % 1000003
        return acc

    return _run
