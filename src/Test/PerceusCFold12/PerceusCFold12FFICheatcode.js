// Imperative native JS implementation; preparation is outside the timed action.

class ImpArena {
  constructor(initCap) {
    const cap = initCap > 1024 ? initCap : 1024;
    this.cap = cap;
    this.tag = new Int32Array(cap);
    this.val = new Int32Array(cap);
    this.l = new Int32Array(cap);
    this.r = new Int32Array(cap);
    this.chain = new Int32Array(8192);
    this.stkNode = new Int32Array(16384);
    this.stkState = new Uint8Array(16384);
    this.stkLeft = new Int32Array(16384);
    this.len = 0;
  }

  grow() {
    const nextCap = this.cap * 2;
    const growArr = (src) => {
      const dst = new Int32Array(nextCap);
      dst.set(src);
      return dst;
    };
    this.tag = growArr(this.tag);
    this.val = growArr(this.val);
    this.l = growArr(this.l);
    this.r = growArr(this.r);
    this.cap = nextCap;
  }

  mk(t, v, l, r) {
    const id = this.len++;
    if (id >= this.cap) {
      this.grow();
    }
    this.tag[id] = t;
    this.val[id] = v;
    this.l[id] = l;
    this.r[id] = r;
    return id;
  }

  build(n, v) {
    if (n === 0) {
      return v === 0 ? this.mk(0, 1, 0, 0) : this.mk(1, v, 0, 0);
    }
    const l = this.build(n - 1, v + 1);
    const r = this.build(n - 1, v > 1 ? v - 1 : 0);
    return this.mk(2, 0, l, r);
  }

  appendOp(op, e1, e2) {
    let sp = 0;
    let cur = e1;
    while (this.tag[cur] === op) {
      if (sp >= this.chain.length) {
        const next = new Int32Array(this.chain.length * 2);
        next.set(this.chain);
        this.chain = next;
      }
      this.chain[sp++] = this.l[cur];
      cur = this.r[cur];
    }
    let res = this.mk(op, 0, cur, e2);
    for (let i = sp - 1; i >= 0; i--) {
      res = this.mk(op, 0, this.chain[i], res);
    }
    return res;
  }

  reassoc(id) {
    const t = this.tag[id];
    if (t === 2 || t === 3) {
      const l = this.reassoc(this.l[id]);
      const r = this.reassoc(this.r[id]);
      return this.appendOp(t, l, r);
    }
    return id;
  }

  ensureStack(sp) {
    if (sp < this.stkNode.length) return;
    const nextCap = this.stkNode.length * 2;
    const n1 = new Int32Array(nextCap);
    n1.set(this.stkNode);
    this.stkNode = n1;
    const s1 = new Uint8Array(nextCap);
    s1.set(this.stkState);
    this.stkState = s1;
    const l1 = new Int32Array(nextCap);
    l1.set(this.stkLeft);
    this.stkLeft = l1;
  }

  fold(root) {
    let sp = 0;
    this.stkNode[0] = root;
    this.stkState[0] = 0;
    sp = 1;
    let last = root;
    while (sp > 0) {
      const top = sp - 1;
      const id = this.stkNode[top];
      const st = this.stkState[top];
      const t = this.tag[id];
      if (t !== 2 && t !== 3) {
        last = id;
        sp--;
      } else if (st === 0) {
        this.stkState[top] = 1;
        this.ensureStack(sp);
        this.stkNode[sp] = this.l[id];
        this.stkState[sp] = 0;
        sp++;
      } else if (st === 1) {
        this.stkLeft[top] = last;
        this.stkState[top] = 2;
        this.ensureStack(sp);
        this.stkNode[sp] = this.r[id];
        this.stkState[sp] = 0;
        sp++;
      } else {
        const a = this.stkLeft[top];
        const b = last;
        sp--;
        const ta = this.tag[a];
        const tb = this.tag[b];
        if (t === 2) {
          if (ta === 1 && tb === 1) {
            last = this.mk(1, (this.val[a] + this.val[b]) % 1000003, 0, 0);
          } else if (ta === 1 && tb === 2) {
            const br = this.r[b];
            const bl = this.l[b];
            if (this.tag[br] === 1) {
              const c = this.mk(1, (this.val[a] + this.val[br]) % 1000003, 0, 0);
              last = this.mk(2, 0, c, bl);
            } else if (this.tag[bl] === 1) {
              const c = this.mk(1, (this.val[a] + this.val[bl]) % 1000003, 0, 0);
              last = this.mk(2, 0, c, br);
            } else {
              last = this.mk(2, 0, a, b);
            }
          } else {
            last = this.mk(2, 0, a, b);
          }
        } else {
          if (ta === 1 && tb === 1) {
            last = this.mk(1, (this.val[a] * this.val[b]) % 1000003, 0, 0);
          } else if (ta === 1 && tb === 3) {
            const br = this.r[b];
            const bl = this.l[b];
            if (this.tag[br] === 1) {
              const c = this.mk(1, (this.val[a] * this.val[br]) % 1000003, 0, 0);
              last = this.mk(3, 0, c, bl);
            } else if (this.tag[bl] === 1) {
              const c = this.mk(1, (this.val[a] * this.val[bl]) % 1000003, 0, 0);
              last = this.mk(3, 0, c, br);
            } else {
              last = this.mk(3, 0, a, b);
            }
          } else {
            last = this.mk(3, 0, a, b);
          }
        }
      }
    }
    return last;
  }

  evalExpr(root) {
    let sp = 0;
    this.stkNode[0] = root;
    this.stkState[0] = 0;
    sp = 1;
    let last = 0;
    while (sp > 0) {
      const top = sp - 1;
      const id = this.stkNode[top];
      const st = this.stkState[top];
      const t = this.tag[id];
      if (t === 0) {
        last = 0;
        sp--;
      } else if (t === 1) {
        last = this.val[id];
        sp--;
      } else if (st === 0) {
        this.stkState[top] = 1;
        this.ensureStack(sp);
        this.stkNode[sp] = this.l[id];
        this.stkState[sp] = 0;
        sp++;
      } else if (st === 1) {
        this.stkLeft[top] = last;
        this.stkState[top] = 2;
        this.ensureStack(sp);
        this.stkNode[sp] = this.r[id];
        this.stkState[sp] = 0;
        sp++;
      } else {
        const a = this.stkLeft[top];
        const b = last;
        sp--;
        last = t === 2 ? (a + b) % 1000003 : (a * b) % 1000003;
      }
    }
    return last;
  }

  run(n) {
    this.len = 0;
    const e = this.build(n, 1);
    const v1 = this.evalExpr(e);
    const v2 = this.evalExpr(this.fold(this.reassoc(e)));
    return (v1 * 3 + v2) % 1000003;
  }
}

export const makeAction = (size) => () => {
  const arena = new ImpArena(65536);
  return (count) => arena.run(count);
};
