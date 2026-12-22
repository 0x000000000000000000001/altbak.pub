// Imperative native JS implementation; preparation is outside the timed action.

class ImpArena {
  constructor(initCap) {
    const cap = initCap > 1024 ? initCap : 1024;
    this.cap = cap;
    this.tag = new Int32Array(cap);
    this.val = new Int32Array(cap);
    this.a = new Int32Array(cap);
    this.b = new Int32Array(cap);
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
    this.a = growArr(this.a);
    this.b = growArr(this.b);
    this.cap = nextCap;
  }

  mk(t, v, a, b) {
    const id = this.len++;
    if (id >= this.cap) {
      this.grow();
    }
    this.tag[id] = t;
    this.val[id] = v;
    this.a[id] = a;
    this.b[id] = b;
    return id;
  }

  static modP(x) {
    const r = x % 1000003;
    return r < 0 ? r + 1000003 : r;
  }

  static pown(a, n) {
    let acc = 1;
    let k = n;
    while (k > 0) {
      const r = (acc * a) % 1000003;
      acc = r < 0 ? r + 1000003 : r;
      k--;
    }
    return acc;
  }

  add(a, b) {
    const ta = this.tag[a];
    const tb = this.tag[b];
    if (ta === 0 && tb === 0) {
      return this.mk(0, ImpArena.modP(this.val[a] + this.val[b]), 0, 0);
    }
    if (ta === 0 && this.val[a] === 0) {
      return b;
    }
    if (tb === 0 && this.val[b] === 0) {
      return a;
    }
    if (tb === 0) {
      return this.add(b, a);
    }
    if (ta === 0 && tb === 2) {
      const ba = this.a[b];
      if (this.tag[ba] === 0) {
        const c = this.mk(0, ImpArena.modP(this.val[a] + this.val[ba]), 0, 0);
        return this.add(c, this.b[b]);
      }
    }
    if (tb === 2 && this.tag[this.a[b]] === 0) {
      return this.add(this.a[b], this.add(a, this.b[b]));
    }
    if (ta === 2) {
      return this.add(this.a[a], this.add(this.b[a], b));
    }
    return this.mk(2, 0, a, b);
  }

  mul(a, b) {
    const ta = this.tag[a];
    const tb = this.tag[b];
    if (ta === 0 && tb === 0) {
      return this.mk(0, ImpArena.modP(this.val[a] * this.val[b]), 0, 0);
    }
    if ((ta === 0 && this.val[a] === 0) || (tb === 0 && this.val[b] === 0)) {
      return this.mk(0, 0, 0, 0);
    }
    if (ta === 0 && this.val[a] === 1) {
      return b;
    }
    if (tb === 0 && this.val[b] === 1) {
      return a;
    }
    if (tb === 0) {
      return this.mul(b, a);
    }
    if (ta === 0 && tb === 3) {
      const ba = this.a[b];
      if (this.tag[ba] === 0) {
        const c = this.mk(0, ImpArena.modP(this.val[a] * this.val[ba]), 0, 0);
        return this.mul(c, this.b[b]);
      }
    }
    if (tb === 3 && this.tag[this.a[b]] === 0) {
      return this.mul(this.a[b], this.mul(a, this.b[b]));
    }
    if (ta === 3) {
      return this.mul(this.a[a], this.mul(this.b[a], b));
    }
    return this.mk(3, 0, a, b);
  }

  pow(a, b) {
    const ta = this.tag[a];
    const tb = this.tag[b];
    if (ta === 0 && tb === 0) {
      return this.mk(0, ImpArena.pown(this.val[a], this.val[b]), 0, 0);
    }
    if (tb === 0 && this.val[b] === 0) {
      return this.mk(0, 1, 0, 0);
    }
    if (tb === 0 && this.val[b] === 1) {
      return a;
    }
    if (ta === 0 && this.val[a] === 0) {
      return this.mk(0, 0, 0, 0);
    }
    return this.mk(4, 0, a, b);
  }

  ln(a) {
    if (this.tag[a] === 0 && this.val[a] === 1) {
      return this.mk(0, 0, 0, 0);
    }
    return this.mk(5, 0, a, 0);
  }

  deriv(x, id) {
    const t = this.tag[id];
    if (t === 0) {
      return this.mk(0, 0, 0, 0);
    }
    if (t === 1) {
      return this.mk(0, this.val[id] === x ? 1 : 0, 0, 0);
    }
    const ea = this.a[id];
    const eb = this.b[id];
    if (t === 2) {
      return this.add(this.deriv(x, ea), this.deriv(x, eb));
    }
    if (t === 3) {
      const db = this.deriv(x, eb);
      const da = this.deriv(x, ea);
      return this.add(this.mul(ea, db), this.mul(eb, da));
    }
    if (t === 4) {
      const p1 = this.pow(ea, eb);
      const da = this.deriv(x, ea);
      const neg1 = this.mk(0, -1, 0, 0);
      const t1 = this.mul(this.mul(eb, da), this.pow(ea, neg1));
      const db = this.deriv(x, eb);
      const t2 = this.mul(this.ln(ea), db);
      return this.mul(p1, this.add(t1, t2));
    }
    const da = this.deriv(x, ea);
    const neg1 = this.mk(0, -1, 0, 0);
    return this.mul(da, this.pow(ea, neg1));
  }

  countNodes(id) {
    const t = this.tag[id];
    if (t <= 1) {
      return 1;
    }
    if (t === 5) {
      return 1 + this.countNodes(this.a[id]);
    }
    return 1 + this.countNodes(this.a[id]) + this.countNodes(this.b[id]);
  }

  run(n) {
    this.len = 0;
    const v1 = this.mk(1, 1, 0, 0);
    const v2 = this.mk(1, 1, 0, 0);
    let e = this.mk(4, 0, v1, v2);
    let acc = 0;
    for (let i = 0; i < n; i++) {
      e = this.deriv(1, e);
      acc = (acc * 31 + this.countNodes(e)) % 1000003;
    }
    return acc;
  }
}

export const makeAction = (size) => () => {
  const arena = new ImpArena(8192);
  return (count) => arena.run(count);
};
