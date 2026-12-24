# Imperative native Python implementation.


def _build_ast(n: int) -> tuple:
    if n == 0:
        return (0, 1)
    return (
        1,
        (2, (0, n), _build_ast(n - 1)),
        (3, _build_ast(n - 1), (0, 1)),
    )


def _eval_ast(node: tuple) -> int:
    typ = node[0]
    if typ == 0:
        return node[1]
    if typ == 1:
        return _eval_ast(node[1]) + _eval_ast(node[2])
    if typ == 2:
        return _eval_ast(node[1]) * _eval_ast(node[2])
    if typ == 3:
        return _eval_ast(node[1]) - _eval_ast(node[2])
    return 0


def runAstTreeFFICheatcode(limit: int) -> int:
    return _eval_ast(_build_ast(limit))
