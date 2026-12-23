// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const fixtureSize = size > 0 ? size | 0 : 0;
  const total0 = fixtureSize * fixtureSize;
  const weights = new Int32Array(total0);
  for (let i = 0; i < total0; i++) {
    weights[i] = 1 + ((i * 29 + 13) % 19);
  }

  return (count) => {
    const sz = count < 0 ? 0 : (count > fixtureSize ? fixtureSize : count | 0);
    if (sz === 0) return 0;
    const total = sz * sz;
    const dist = new Int32Array(total);
    dist.fill(1000000000);
    let cap = total * 4 + 4;
    let hd = new Int32Array(cap);
    let hn = new Int32Array(cap);
    const w0 = weights[0];
    dist[0] = w0;
    hd[0] = w0;
    hn[0] = 0;
    let hsz = 1;
    const nbs = new Int32Array(4);

    while (hsz > 0) {
      const d = hd[0];
      const u = hn[0];
      hsz--;
      if (hsz > 0) {
        hd[0] = hd[hsz];
        hn[0] = hn[hsz];
        let idx = 0;
        for (;;) {
          const l = (idx << 1) + 1;
          if (l >= hsz) break;
          let s = l;
          const rIdx = l + 1;
          if (rIdx < hsz && hd[rIdx] < hd[l]) {
            s = rIdx;
          }
          if (hd[s] < hd[idx]) {
            const td = hd[idx]; hd[idx] = hd[s]; hd[s] = td;
            const tn = hn[idx]; hn[idx] = hn[s]; hn[s] = tn;
            idx = s;
          } else {
            break;
          }
        }
      }
      if (d > dist[u]) continue;
      const r = (u / sz) | 0;
      const c = u - r * sz;
      let nn = 0;
      if (r > 0) nbs[nn++] = u - sz;
      if (r + 1 < sz) nbs[nn++] = u + sz;
      if (c > 0) nbs[nn++] = u - 1;
      if (c + 1 < sz) nbs[nn++] = u + 1;
      for (let k = 0; k < nn; k++) {
        const v = nbs[k];
        const nd = d + weights[v];
        if (nd < dist[v]) {
          dist[v] = nd;
          if (hsz === cap) {
            cap <<= 1;
            const nhd = new Int32Array(cap); nhd.set(hd); hd = nhd;
            const nhn = new Int32Array(cap); nhn.set(hn); hn = nhn;
          }
          let idx = hsz++;
          hd[idx] = nd;
          hn[idx] = v;
          while (idx > 0) {
            const p = (idx - 1) >> 1;
            if (hd[idx] < hd[p]) {
              const td = hd[idx]; hd[idx] = hd[p]; hd[p] = td;
              const tn = hn[idx]; hn[idx] = hn[p]; hn[p] = tn;
              idx = p;
            } else {
              break;
            }
          }
        }
      }
    }

    let acc = 0;
    for (let i = 0; i < total; i++) {
      acc = (acc * 7 + dist[i]) % 1000003;
    }
    return acc | 0;
  };
};
