# FP-style native Python implementation (immutable linked list).

from functools import reduce


def _range(start: int):
    def _to(end: int):
        return reduce(lambda acc, curr: (curr, acc), range(end, start - 1, -1), None)

    return _to


def _filter_evens(lst):
    acc = None
    cur = lst
    while cur is not None:
        head, cur = cur
        if head % 2 == 0:
            acc = (head, acc)
    return acc


def _foldl(f):
    def _with_acc(init):
        def _over(lst):
            acc = init
            cur = lst
            while cur is not None:
                head, cur = cur
                acc = f(acc)(head)
            return acc

        return _over

    return _with_acc


def runListOpsFFI(limit: int) -> int:
    n = int(limit)
    return _foldl(lambda acc: lambda x: acc + x)(0)(_filter_evens(_range(1)(n)))
