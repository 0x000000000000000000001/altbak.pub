# FP-style native Python implementation.


def _build_tree(n: int) -> tuple:
    if n == 0:
        return ("Val", 1)
    return (
        "Add",
        ("Mul", ("Val", n), _build_tree(n - 1)),
        ("Sub", _build_tree(n - 1), ("Val", 1)),
    )


def _evaluate(tree: tuple) -> int:
    kind = tree[0]
    if kind == "Val":
        return tree[1]
    if kind == "Add":
        return _evaluate(tree[1]) + _evaluate(tree[2])
    if kind == "Mul":
        return _evaluate(tree[1]) * _evaluate(tree[2])
    if kind == "Sub":
        return _evaluate(tree[1]) - _evaluate(tree[2])
    raise ValueError("Invalid expression")


def runAstTreeFFI(depth: int) -> int:
    return _evaluate(_build_tree(depth))
