# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    cats = ("books", "food", "tech", "home", "music", "games", "tools", "sport")
    lines = []
    for i in range(size):
        qty = 1 + ((i * 3) % 9)
        price = 100 + ((i * 47 + 19) % 900)
        note = f'"item, {i}"' if i % 5 == 0 else f"item_{i}"
        lines.append(f"{i},{cats[i % 8]},{qty},{price},{note}")
    csv_text = "\n".join(lines)

    def _run(_count: int) -> int:
        stats: dict[str, list[int]] = {}
        p = 0
        slen = len(csv_text)
        while p < slen:
            nl = csv_text.find("\n", p)
            if nl < 0:
                nl = slen

            c0 = csv_text.find(",", p, nl)
            if c0 < 0:
                p = nl + 1
                continue
            p = c0 + 1

            c1 = csv_text.find(",", p, nl)
            if c1 < 0:
                c1 = nl
            cat = csv_text[p:c1]
            p = c1 + 1 if c1 < nl else nl

            qty = 0
            while p < nl:
                d = ord(csv_text[p]) - 48
                if d < 0 or d > 9:
                    break
                qty = qty * 10 + d
                p += 1
            while p < nl and csv_text[p] != ",":
                p += 1
            if p < nl:
                p += 1

            price = 0
            while p < nl:
                d = ord(csv_text[p]) - 48
                if d < 0 or d > 9:
                    break
                price = price * 10 + d
                p += 1
            p = nl + 1

            if cat == "":
                continue
            amt = qty * price
            st = stats.get(cat)
            if st is not None:
                st[0] += 1
                st[1] += amt
                if amt > st[2]:
                    st[2] = amt
            else:
                stats[cat] = [1, amt, amt]

        acc = 0
        for key in sorted(stats.keys()):
            st = stats[key]
            acc = (acc * 31 + st[0] * 7 + st[1] + st[2]) % 1000003
        return acc

    return _run
