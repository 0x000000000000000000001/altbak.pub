# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    tags = [0] * size
    as_ = [0] * size
    bs = [0] * size
    ss = [""] * size
    cs = [0] * size
    for i in range(size):
        t = i % 6
        tags[i] = t
        if t == 1:
            bs[i] = 1 if (i & 1) == 0 else 0
        elif t == 2:
            as_[i] = i * 7
        elif t == 3:
            ss[i] = f"str_{i % 31}"
        elif t == 4:
            as_[i] = i
            ss[i] = f"p_{i % 19}"
        elif t == 5:
            as_[i] = i
            ss[i] = f"n_{i % 23}"
            cs[i] = i * 3

    def _run(count: int) -> int:
        acc = 0
        limit = count - 1
        for i in range(limit):
            tx = tags[i]
            c = tx - tags[i + 1]
            if c == 0:
                if tx == 1:
                    c = bs[i] - bs[i + 1]
                elif tx == 2:
                    c = as_[i] - as_[i + 1]
                elif tx == 3:
                    sx = ss[i]
                    sy = ss[i + 1]
                    c = -1 if sx < sy else (1 if sx > sy else 0)
                elif tx == 4:
                    if as_[i] != as_[i + 1]:
                        c = as_[i] - as_[i + 1]
                    else:
                        sx = ss[i]
                        sy = ss[i + 1]
                        c = -1 if sx < sy else (1 if sx > sy else 0)
                elif tx == 5:
                    if as_[i] != as_[i + 1]:
                        c = as_[i] - as_[i + 1]
                    elif ss[i] != ss[i + 1]:
                        c = -1 if ss[i] < ss[i + 1] else 1
                    else:
                        c = cs[i] - cs[i + 1]
            eq_bit = 1 if c == 0 else 0
            cmp_bit = 2 if c < 0 else (3 if c == 0 else 5)
            show_len = 0
            if (i & 3) == 0:
                if tx == 0:
                    show_len = 5
                elif tx == 1:
                    show_len = 12 if bs[i] else 13
                elif tx == 2:
                    show_len = len(f"(GInt {as_[i]})")
                elif tx == 3:
                    show_len = 9 + len(ss[i])
                elif tx == 4:
                    show_len = len(f'(GPair {as_[i]} "{ss[i]}")')
                else:
                    show_len = len(f'(GNode {as_[i]} "{ss[i]}" {cs[i]})')
            acc = (acc + eq_bit + cmp_bit + show_len) % 1000003
        return acc

    return _run
