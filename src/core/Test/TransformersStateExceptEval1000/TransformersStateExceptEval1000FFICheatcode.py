# Imperative native Python implementation; preparation is outside the timed action.


def makeAction(size: int):
    ops = [(i * 37 + 13) % 997 for i in range(size)]

    def _run(count: int) -> int:
        r0 = 42
        r1 = 43
        acc = 0
        for i in range(count):
            op = ops[i]
            kind = op % 5
            if kind == 0:
                nr0 = (r0 + op * 3 + 7) % 1000003
                acc = (acc + r0) % 1000003
                r0 = nr0
            elif kind == 1:
                nr1 = (r1 + r0 + 11) % 1000003
                acc = (acc + r1) % 1000003
                r1 = nr1
            elif kind == 2:
                r0 = (r0 * 3 + r1 + 1) % 1000003
            elif kind == 3:
                acc = (acc + (17 if op % 15 == 3 else op)) % 1000003
            else:
                acc = (acc + r0 + r1) % 1000003
                r0, r1 = r1, r0
        return (acc + r0 * 7 + r1 * 13) % 1000003

    return _run
