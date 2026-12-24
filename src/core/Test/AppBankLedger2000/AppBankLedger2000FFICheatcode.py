# Imperative native Python implementation; preparation is outside the timed action.

MOD = 1000003


def makeAction(size: int):
    names = [f"acct_{i}" for i in range(64)]
    t_kind = [0] * size
    t_src = [""] * size
    t_dst = [""] * size
    t_amt = [0] * size
    for i in range(size):
        if i < 64:
            t_kind[i] = 0
            t_src[i] = names[i]
            t_amt[i] = 500 + ((i * 37) % 500)
        else:
            m = i % 5
            if m == 0:
                t_kind[i] = 0
                t_src[i] = names[(i * 7) & 63]
                t_amt[i] = 50 + ((i * 13) % 200)
            elif m == 1:
                t_kind[i] = 1
                t_src[i] = names[(i * 11) & 63]
                t_amt[i] = 30 + ((i * 17) % 300)
            else:
                t_kind[i] = 2
                t_src[i] = names[(i * 13 + 3) & 63]
                t_dst[i] = names[(i * 29 + 7) & 63]
                t_amt[i] = 20 + ((i * 19) % 180)

    def _run(count: int) -> int:
        bals: dict[str, int] = {}
        rej = 0
        fees = 0
        for i in range(count):
            k = t_kind[i]
            if k == 0:
                src = t_src[i]
                bals[src] = bals.get(src, 0) + t_amt[i]
            elif k == 1:
                src = t_src[i]
                amt = t_amt[i]
                cur = bals.get(src, 0)
                if cur < amt:
                    rej += 1
                else:
                    bals[src] = cur - amt
            else:
                amt = t_amt[i]
                fee = amt // 50
                if fee < 1:
                    fee = 1
                src = t_src[i]
                dst = t_dst[i]
                cur_s = bals.get(src, 0)
                if src == dst or cur_s < amt + fee:
                    rej += 1
                else:
                    bals[src] = cur_s - amt - fee
                    bals[dst] = bals.get(dst, 0) + amt
                    fees = (fees + fee) % MOD

        bsum = 0
        for key in sorted(bals):
            bsum = (bsum * 3 + bals[key]) % MOD
        return (bsum + fees * 7 + rej * 19) % MOD

    return _run
