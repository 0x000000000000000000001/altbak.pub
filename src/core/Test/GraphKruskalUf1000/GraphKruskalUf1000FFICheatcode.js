// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const fixtureN = size > 0 ? size | 0 : 0;
  const totalEdges = fixtureN * 3;
  const eu = new Int32Array(totalEdges);
  const ev = new Int32Array(totalEdges);
  const ew = new Int32Array(totalEdges);
  let k = 0;
  for (let u = 0; u < fixtureN; u++) {
    eu[k] = u;
    ev[k] = (u + 1) % fixtureN;
    ew[k] = 1 + ((u * 17 + 3) % 997);
    k++;

    eu[k] = u;
    ev[k] = (u * 7 + 13) % fixtureN;
    ew[k] = 1 + ((u * 31 + 11) % 997);
    k++;

    eu[k] = u;
    ev[k] = (u * 13 + 29) % fixtureN;
    ew[k] = 1 + ((u * 47 + 5) % 997);
    k++;
  }

  return (count) => {
    const n = count < 0 ? 0 : (count > fixtureN ? fixtureN : count | 0);
    if (n <= 1) return 0;
    const m = n * 3;
    const usePacked = m <= 0x100000;
    let order;
    if (usePacked) {
      order = new Int32Array(m);
      for (let i = 0; i < m; i++) {
        order[i] = (ew[i] << 20) | i;
      }
      order.sort();
    } else {
      order = new Float64Array(m);
      for (let i = 0; i < m; i++) {
        order[i] = ew[i] * 4294967296 + i;
      }
      order.sort();
    }

    const par = new Int32Array(n);
    const rnk = new Uint8Array(n);
    for (let i = 0; i < n; i++) {
      par[i] = i;
    }

    let total = 0;
    let taken = 0;
    const limit = n - 1;
    for (let i = 0; i < m && taken < limit; i++) {
      const idx = usePacked ? (order[i] & 0xFFFFF) : (order[i] % 4294967296);
      const u = eu[idx];
      const v = ev[idx];
      if (u >= n || v >= n) continue;
      let ru = u;
      while (par[ru] !== ru) {
        par[ru] = par[par[ru]];
        ru = par[ru];
      }
      let rv = v;
      while (par[rv] !== rv) {
        par[rv] = par[par[rv]];
        rv = par[rv];
      }
      if (ru !== rv) {
        if (rnk[ru] < rnk[rv]) {
          par[ru] = rv;
        } else if (rnk[ru] > rnk[rv]) {
          par[rv] = ru;
        } else {
          par[rv] = ru;
          rnk[ru]++;
        }
        total = (total + ew[idx]) % 1000003;
        taken++;
      }
    }
    return ((total * 13 + taken) % 1000003) | 0;
  };
};
