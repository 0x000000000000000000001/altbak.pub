# Imperative native Python implementation; preparation is outside the timed action.

from typing import Callable


class _ImpArena:
    __slots__ = ("cap", "tag", "val", "l", "r", "chain", "stk_node", "stk_state", "stk_left", "length")

    def __init__(self, init_cap: int) -> None:
        cap = init_cap if init_cap > 1024 else 1024
        self.cap = cap
        self.tag = [0] * cap
        self.val = [0] * cap
        self.l = [0] * cap
        self.r = [0] * cap
        self.chain = [0] * 8192
        self.stk_node = [0] * 16384
        self.stk_state = [0] * 16384
        self.stk_left = [0] * 16384
        self.length = 0

    def _grow(self) -> None:
        extra = [0] * self.cap
        self.tag.extend(extra)
        self.val.extend(extra)
        self.l.extend(extra)
        self.r.extend(extra)
        self.cap *= 2

    def mk(self, t: int, v: int, left: int, right: int) -> int:
        node_id = self.length
        self.length = node_id + 1
        if node_id >= self.cap:
            self._grow()
        self.tag[node_id] = t
        self.val[node_id] = v
        self.l[node_id] = left
        self.r[node_id] = right
        return node_id

    def build(self, n: int, v: int) -> int:
        if n == 0:
            return self.mk(0, 1, 0, 0) if v == 0 else self.mk(1, v, 0, 0)
        left = self.build(n - 1, v + 1)
        right = self.build(n - 1, v - 1 if v > 1 else 0)
        return self.mk(2, 0, left, right)

    def append_op(self, op: int, e1: int, e2: int) -> int:
        sp = 0
        cur = e1
        tag = self.tag
        left = self.l
        right = self.r
        chain = self.chain
        while tag[cur] == op:
            if sp >= len(chain):
                chain.extend([0] * len(chain))
            chain[sp] = left[cur]
            sp += 1
            cur = right[cur]
        res = self.mk(op, 0, cur, e2)
        for i in range(sp - 1, -1, -1):
            res = self.mk(op, 0, chain[i], res)
        return res

    def reassoc(self, node_id: int) -> int:
        t = self.tag[node_id]
        if t == 2 or t == 3:
            left = self.reassoc(self.l[node_id])
            right = self.reassoc(self.r[node_id])
            return self.append_op(t, left, right)
        return node_id

    def _ensure_stack(self, sp: int) -> None:
        if sp < len(self.stk_node):
            return
        extra = [0] * len(self.stk_node)
        self.stk_node.extend(extra)
        self.stk_state.extend(extra)
        self.stk_left.extend(extra)

    def fold(self, root: int) -> int:
        stk_node = self.stk_node
        stk_state = self.stk_state
        stk_left = self.stk_left
        stk_node[0] = root
        stk_state[0] = 0
        sp = 1
        last = root
        while sp > 0:
            top = sp - 1
            node_id = stk_node[top]
            st = stk_state[top]
            t = self.tag[node_id]
            if t != 2 and t != 3:
                last = node_id
                sp -= 1
            elif st == 0:
                stk_state[top] = 1
                self._ensure_stack(sp)
                stk_node[sp] = self.l[node_id]
                stk_state[sp] = 0
                sp += 1
            elif st == 1:
                stk_left[top] = last
                stk_state[top] = 2
                self._ensure_stack(sp)
                stk_node[sp] = self.r[node_id]
                stk_state[sp] = 0
                sp += 1
            else:
                a = stk_left[top]
                b = last
                sp -= 1
                ta = self.tag[a]
                tb = self.tag[b]
                if t == 2:
                    if ta == 1 and tb == 1:
                        last = self.mk(1, (self.val[a] + self.val[b]) % 1000003, 0, 0)
                    elif ta == 1 and tb == 2:
                        br = self.r[b]
                        bl = self.l[b]
                        if self.tag[br] == 1:
                            c = self.mk(1, (self.val[a] + self.val[br]) % 1000003, 0, 0)
                            last = self.mk(2, 0, c, bl)
                        elif self.tag[bl] == 1:
                            c = self.mk(1, (self.val[a] + self.val[bl]) % 1000003, 0, 0)
                            last = self.mk(2, 0, c, br)
                        else:
                            last = self.mk(2, 0, a, b)
                    else:
                        last = self.mk(2, 0, a, b)
                else:
                    if ta == 1 and tb == 1:
                        last = self.mk(1, (self.val[a] * self.val[b]) % 1000003, 0, 0)
                    elif ta == 1 and tb == 3:
                        br = self.r[b]
                        bl = self.l[b]
                        if self.tag[br] == 1:
                            c = self.mk(1, (self.val[a] * self.val[br]) % 1000003, 0, 0)
                            last = self.mk(3, 0, c, bl)
                        elif self.tag[bl] == 1:
                            c = self.mk(1, (self.val[a] * self.val[bl]) % 1000003, 0, 0)
                            last = self.mk(3, 0, c, br)
                        else:
                            last = self.mk(3, 0, a, b)
                    else:
                        last = self.mk(3, 0, a, b)
        return last

    def eval_expr(self, root: int) -> int:
        stk_node = self.stk_node
        stk_state = self.stk_state
        stk_left = self.stk_left
        tag = self.tag
        val = self.val
        left = self.l
        right = self.r
        stk_node[0] = root
        stk_state[0] = 0
        sp = 1
        last = 0
        while sp > 0:
            top = sp - 1
            node_id = stk_node[top]
            st = stk_state[top]
            t = tag[node_id]
            if t == 0:
                last = 0
                sp -= 1
            elif t == 1:
                last = val[node_id]
                sp -= 1
            elif st == 0:
                stk_state[top] = 1
                self._ensure_stack(sp)
                stk_node[sp] = left[node_id]
                stk_state[sp] = 0
                sp += 1
            elif st == 1:
                stk_left[top] = last
                stk_state[top] = 2
                self._ensure_stack(sp)
                stk_node[sp] = right[node_id]
                stk_state[sp] = 0
                sp += 1
            else:
                a = stk_left[top]
                b = last
                sp -= 1
                last = (a + b) % 1000003 if t == 2 else (a * b) % 1000003
        return last

    def run(self, n: int) -> int:
        self.length = 0
        e = self.build(n, 1)
        v1 = self.eval_expr(e)
        v2 = self.eval_expr(self.fold(self.reassoc(e)))
        return (v1 * 3 + v2) % 1000003


def makeAction(_size: int) -> Callable[[int], int]:
    arena = _ImpArena(65536)

    def _run(count: int) -> int:
        return arena.run(count)

    return _run
