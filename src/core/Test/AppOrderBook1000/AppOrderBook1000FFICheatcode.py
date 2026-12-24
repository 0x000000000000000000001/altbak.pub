# Imperative native Python implementation; preparation is outside the timed action.

from bisect import insort
from collections import deque

MOD = 1000003


def makeAction(size: int):
    o_is_buy = [1 if (i & 1) == 0 else 0 for i in range(size)]
    o_price = [95 + ((i * 17 + 3) % 20) for i in range(size)]
    o_qty = [1 + ((i * 7 + 2) % 15) for i in range(size)]

    def _run(count: int) -> int:
        # bid_prices kept ascending (best bid at end)
        # ask_prices kept ascending negated or descending (best ask at end)
        bid_prices: list[int] = []
        bid_levels: dict[int, deque[int]] = {}
        ask_prices: list[int] = []
        ask_levels: dict[int, deque[int]] = {}
        vol = 0
        turn = 0

        for i in range(count):
            price = o_price[i]
            rem = o_qty[i]
            if o_is_buy[i] == 1:
                while rem > 0 and ask_prices:
                    ap = -ask_prices[-1]
                    if ap > price:
                        break
                    filled = 0
                    q = ask_levels[ap]
                    while rem > 0 and q:
                        front = q[0]
                        if front <= rem:
                            rem -= front
                            filled += front
                            q.popleft()
                        else:
                            q[0] = front - rem
                            filled += rem
                            rem = 0
                    if not q:
                        del ask_levels[ap]
                        ask_prices.pop()
                    vol = (vol + filled) % MOD
                    turn = (turn + filled * ap) % MOD
                if rem > 0:
                    lvl = bid_levels.get(price)
                    if lvl is not None:
                        lvl.append(rem)
                    else:
                        bid_levels[price] = deque((rem,))
                        insort(bid_prices, price)
            else:
                while rem > 0 and bid_prices:
                    bp = bid_prices[-1]
                    if bp < price:
                        break
                    filled = 0
                    q = bid_levels[bp]
                    while rem > 0 and q:
                        front = q[0]
                        if front <= rem:
                            rem -= front
                            filled += front
                            q.popleft()
                        else:
                            q[0] = front - rem
                            filled += rem
                            rem = 0
                    if not q:
                        del bid_levels[bp]
                        bid_prices.pop()
                    vol = (vol + filled) % MOD
                    turn = (turn + filled * bp) % MOD
                if rem > 0:
                    lvl = ask_levels.get(price)
                    if lvl is not None:
                        lvl.append(rem)
                    else:
                        ask_levels[price] = deque((rem,))
                        insort(ask_prices, -price)

        bc = 0
        for q in bid_levels.values():
            bc += len(q)
        ac = 0
        for q in ask_levels.values():
            ac += len(q)
        return (turn + vol * 7 + bc * 13 + ac * 19) % MOD

    return _run
