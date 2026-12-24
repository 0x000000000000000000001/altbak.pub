# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


def makeAction(_size: int) -> Callable[[int], int]:
    mul = 17
    bias = 31
    limit = 650

    def _run(n: int) -> int:
        balance = 100
        fee_acc = 0
        tx_count = 0
        streak = 1

        for i in range(n):
            amount = (i * mul + bias + tx_count * 7) % 1009
            fee = (amount + streak * 3) % 41
            if amount > limit and i % 5 == 0:
                code = (amount - limit) % 251
                fee_acc = (fee_acc + code + 1) % 1000003
                streak = 0
            else:
                balance = (balance + amount) % 1000003
                fee_acc = (fee_acc + fee) % 1000003
                tx_count += 1
                if i % 3 == 0:
                    bonus = (streak * mul + fee + bias) % 97
                    balance = (balance + bonus) % 1000003
                    streak += 1

        return (balance + fee_acc * 3 + tx_count * 7 + streak * 13) % 1000003

    return _run
