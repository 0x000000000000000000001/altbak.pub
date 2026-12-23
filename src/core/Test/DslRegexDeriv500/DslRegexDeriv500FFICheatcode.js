// Imperative native JS implementation; preparation is outside the timed action.

class ImpArena {
  constructor(initCap) {
    // Tags: 0=Empty, 1=Eps, 2=Lit, 3=Alt, 4=Seq, 5=Star
    const cap = initCap > 1024 ? initCap : 1024;
    this.cap = cap;
    this.tag = new Int32Array(cap);
    this.ch = new Int32Array(cap);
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
    this.ch = growArr(this.ch);
    this.a = growArr(this.a);
    this.b = growArr(this.b);
    this.cap = nextCap;
  }

  mk(t, c, a, b) {
    const id = this.len++;
    if (id >= this.cap) {
      this.grow();
    }
    this.tag[id] = t;
    this.ch[id] = c;
    this.a[id] = a;
    this.b[id] = b;
    return id;
  }

  eq(x, y) {
    if (x === y) {
      return true;
    }
    const tx = this.tag[x];
    if (tx !== this.tag[y]) {
      return false;
    }
    if (tx <= 1) {
      return true;
    }
    if (tx === 2) {
      return this.ch[x] === this.ch[y];
    }
    if (tx === 5) {
      return this.eq(this.a[x], this.a[y]);
    }
    return this.eq(this.a[x], this.a[y]) && this.eq(this.b[x], this.b[y]);
  }

  nullable(id) {
    const t = this.tag[id];
    if (t === 0 || t === 2) {
      return false;
    }
    if (t === 1 || t === 5) {
      return true;
    }
    if (t === 3) {
      return this.nullable(this.a[id]) || this.nullable(this.b[id]);
    }
    return this.nullable(this.a[id]) && this.nullable(this.b[id]);
  }

  alt(a, b) {
    if (this.tag[a] === 0) {
      return b;
    }
    if (this.tag[b] === 0) {
      return a;
    }
    if (this.eq(a, b)) {
      return a;
    }
    return this.mk(3, 0, a, b);
  }

  seq(a, b) {
    const ta = this.tag[a];
    const tb = this.tag[b];
    if (ta === 0 || tb === 0) {
      return 0;
    }
    if (ta === 1) {
      return b;
    }
    if (tb === 1) {
      return a;
    }
    return this.mk(4, 0, a, b);
  }

  deriv(c, id) {
    const t = this.tag[id];
    if (t <= 1) {
      return 0;
    }
    if (t === 2) {
      return this.ch[id] === c ? 1 : 0;
    }
    if (t === 3) {
      const da = this.deriv(c, this.a[id]);
      const db = this.deriv(c, this.b[id]);
      return this.alt(da, db);
    }
    if (t === 4) {
      const ra = this.a[id];
      const rb = this.b[id];
      const da = this.seq(this.deriv(c, ra), rb);
      if (this.nullable(ra)) {
        return this.alt(da, this.deriv(c, rb));
      }
      return da;
    }
    return this.seq(this.deriv(c, this.a[id]), id);
  }

  run(samples, count) {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      this.len = 0;
      this.mk(0, 0, 0, 0); // 0 = Empty
      this.mk(1, 0, 0, 0); // 1 = Eps
      const la = this.mk(2, 97, 0, 0); // 'a'
      const lb = this.mk(2, 98, 0, 0); // 'b'
      const ab = this.mk(5, 0, this.mk(3, 0, la, lb), 0);
      const p4 = this.mk(4, 0, this.mk(2, 98, 0, 0), ab);
      const p3 = this.mk(4, 0, this.mk(2, 98, 0, 0), p4);
      const p2 = this.mk(4, 0, this.mk(2, 97, 0, 0), p3);
      let cur = this.mk(4, 0, ab, p2);
      const s = samples[i];
      const slen = s.length;
      for (let j = 0; j < slen && this.tag[cur] !== 0; j++) {
        cur = this.deriv(s.charCodeAt(j), cur);
      }
      if (this.tag[cur] !== 0 && this.nullable(cur)) {
        acc = (acc * 3 + 1) % 1000003;
      } else {
        acc = (acc * 3) % 1000003;
      }
    }
    return acc;
  }
}

export const makeAction = (size) => () => {
  const bodies = ['aababbaaba', 'bbbaabaaab', 'abababbbaa', 'aaaaaaaaab', 'bababababb'];
  const samples = new Array(size);
  for (let i = 0; i < size; i++) {
    const body = bodies[i % 5];
    samples[i] = i % 2 === 0 ? body + 'ab' : 'ba' + body;
  }
  const arena = new ImpArena(2048);
  return (count) => arena.run(samples, count);
};
