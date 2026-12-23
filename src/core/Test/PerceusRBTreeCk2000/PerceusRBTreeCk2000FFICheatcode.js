// Imperative native JS implementation; preparation is outside the timed action.

class ImpArena {
  constructor(initCap) {
    const cap = initCap > 16 ? initCap : 16;
    this.cap = cap;
    this.color = new Int32Array(cap);
    this.left = new Int32Array(cap);
    this.key = new Int32Array(cap);
    this.val = new Int32Array(cap);
    this.right = new Int32Array(cap);
    this.color[0] = 1;
    this.len = 1;
    this.snaps = new Int32Array(1024);
  }

  grow() {
    const nextCap = this.cap * 2;
    const growArr = (src) => {
      const dst = new Int32Array(nextCap);
      dst.set(src);
      return dst;
    };
    this.color = growArr(this.color);
    this.left = growArr(this.left);
    this.key = growArr(this.key);
    this.val = growArr(this.val);
    this.right = growArr(this.right);
    this.cap = nextCap;
  }

  alloc(c, l, k, v, r) {
    const id = this.len++;
    if (id >= this.cap) {
      this.grow();
    }
    this.color[id] = c;
    this.left[id] = l;
    this.key[id] = k;
    this.val[id] = v;
    this.right[id] = r;
    return id;
  }

  balance1(kv, vv, t, x) {
    if (x === 0) {
      return 0;
    }
    const xl = this.left[x];
    const xr = this.right[x];
    const xk = this.key[x];
    const xv = this.val[x];
    if (xl !== 0 && this.color[xl] === 0) {
      const lNew = this.alloc(1, this.left[xl], this.key[xl], this.val[xl], this.right[xl]);
      const rNew = this.alloc(1, xr, kv, vv, t);
      return this.alloc(0, lNew, xk, xv, rNew);
    }
    if (xr !== 0 && this.color[xr] === 0) {
      const lNew = this.alloc(1, xl, xk, xv, this.left[xr]);
      const rNew = this.alloc(1, this.right[xr], kv, vv, t);
      return this.alloc(0, lNew, this.key[xr], this.val[xr], rNew);
    }
    const lNew = this.alloc(0, xl, xk, xv, xr);
    return this.alloc(1, lNew, kv, vv, t);
  }

  balance2(t, kv, vv, x) {
    if (x === 0) {
      return 0;
    }
    const xl = this.left[x];
    const xr = this.right[x];
    const xk = this.key[x];
    const xv = this.val[x];
    if (xl !== 0 && this.color[xl] === 0) {
      const lNew = this.alloc(1, t, kv, vv, this.left[xl]);
      const rNew = this.alloc(1, this.right[xl], xk, xv, xr);
      return this.alloc(0, lNew, this.key[xl], this.val[xl], rNew);
    }
    if (xr !== 0 && this.color[xr] === 0) {
      const lNew = this.alloc(1, t, kv, vv, xl);
      const rNew = this.alloc(1, this.left[xr], this.key[xr], this.val[xr], this.right[xr]);
      return this.alloc(0, lNew, xk, xv, rNew);
    }
    const rNew = this.alloc(0, xl, xk, xv, xr);
    return this.alloc(1, t, kv, vv, rNew);
  }

  ins(t, kx, vx) {
    if (t === 0) {
      return this.alloc(0, 0, kx, vx, 0);
    }
    const tc = this.color[t];
    const tl = this.left[t];
    const tk = this.key[t];
    const tv = this.val[t];
    const tr = this.right[t];
    if (tc === 0) {
      if (kx < tk) {
        return this.alloc(0, this.ins(tl, kx, vx), tk, tv, tr);
      }
      if (tk < kx) {
        return this.alloc(0, tl, tk, tv, this.ins(tr, kx, vx));
      }
      return this.alloc(0, tl, kx, vx, tr);
    }
    if (kx < tk) {
      if (tl !== 0 && this.color[tl] === 0) {
        return this.balance1(tk, tv, tr, this.ins(tl, kx, vx));
      }
      return this.alloc(1, this.ins(tl, kx, vx), tk, tv, tr);
    }
    if (tk < kx) {
      if (tr !== 0 && this.color[tr] === 0) {
        return this.balance2(tl, tk, tv, this.ins(tr, kx, vx));
      }
      return this.alloc(1, tl, tk, tv, this.ins(tr, kx, vx));
    }
    return this.alloc(1, tl, kx, vx, tr);
  }

  insert(t, k, v) {
    const wasRed = t !== 0 && this.color[t] === 0;
    const res = this.ins(t, k, v);
    if (wasRed && res !== 0) {
      return this.alloc(1, this.left[res], this.key[res], this.val[res], this.right[res]);
    }
    return res;
  }

  run(count) {
    this.len = 1;
    const needSnaps = ((count / 5) | 0) + 4;
    if (this.snaps.length < needSnaps) {
      this.snaps = new Int32Array(needSnaps);
    }
    const snaps = this.snaps;
    let nSnaps = 0;
    let t = 0;
    for (let i = 0; i < count; i++) {
      const key = (i * 37 + 13) % count;
      const val = (i * 7 + 1) % 997;
      t = this.insert(t, key, val);
      if (i % 5 === 0) {
        snaps[nSnaps++] = t;
      }
    }
    snaps[nSnaps++] = t;
    const keys = this.key;
    const vals = this.val;
    const lefts = this.left;
    const rights = this.right;
    let total = 0;
    for (let s = nSnaps - 1; s >= 0; s--) {
      const tr = snaps[s];
      let acc = 0;
      for (let i = 12; i > 0; i--) {
        const k = (i * 167) % 2000;
        let cur = tr;
        let found = 0;
        while (cur !== 0) {
          const ck = keys[cur];
          if (k < ck) {
            cur = lefts[cur];
          } else if (ck < k) {
            cur = rights[cur];
          } else {
            found = vals[cur];
            break;
          }
        }
        acc = (acc + found) % 1000003;
      }
      total = (total * 3 + acc) % 1000003;
    }
    return total;
  }
}

export const makeAction = (size) => () => {
  const arena = new ImpArena(size * 32);
  return (count) => arena.run(count);
};
