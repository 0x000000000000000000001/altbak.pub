// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const syms = new Uint8Array(n0);
  for (let i = 0; i < n0; i++) {
    syms[i] = (i * 37 + 11) % 256;
  }

  return (count) => {
    const k = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    const freqs = new Int32Array(256);
    for (let i = 0; i < k; i++) {
      freqs[syms[i]]++;
    }

    const nw = new Int32Array(512);
    const nsym = new Int32Array(512);
    const nl = new Int32Array(512);
    const nr = new Int32Array(512);
    const heap = new Int32Array(256);
    let np = 0;
    let hsz = 0;

    for (let i = 0; i < 256; i++) {
      const w = freqs[i];
      if (w > 0) {
        nw[np] = w;
        nsym[np] = i;
        nl[np] = -1;
        nr[np] = -1;
        let idx = hsz++;
        heap[idx] = np++;
        while (idx > 0) {
          const p = (idx - 1) >> 1;
          if (nw[heap[idx]] < nw[heap[p]]) {
            const t = heap[idx]; heap[idx] = heap[p]; heap[p] = t;
            idx = p;
          } else {
            break;
          }
        }
      }
    }

    let bits = 0;
    if (hsz > 0) {
      while (hsz > 1) {
        const a = heap[0];
        hsz--;
        heap[0] = heap[hsz];
        let idx = 0;
        for (;;) {
          const l = (idx << 1) + 1;
          if (l >= hsz) break;
          let s = l;
          const rIdx = l + 1;
          if (rIdx < hsz && nw[heap[rIdx]] < nw[heap[l]]) {
            s = rIdx;
          }
          if (nw[heap[s]] < nw[heap[idx]]) {
            const t = heap[idx]; heap[idx] = heap[s]; heap[s] = t;
            idx = s;
          } else {
            break;
          }
        }

        const b = heap[0];
        hsz--;
        heap[0] = heap[hsz];
        if (hsz > 0) {
          idx = 0;
          for (;;) {
            const l = (idx << 1) + 1;
            if (l >= hsz) break;
            let s = l;
            const rIdx = l + 1;
            if (rIdx < hsz && nw[heap[rIdx]] < nw[heap[l]]) {
              s = rIdx;
            }
            if (nw[heap[s]] < nw[heap[idx]]) {
              const t = heap[idx]; heap[idx] = heap[s]; heap[s] = t;
              idx = s;
            } else {
              break;
            }
          }
        }

        nw[np] = nw[a] + nw[b];
        nsym[np] = -1;
        nl[np] = a;
        nr[np] = b;
        idx = hsz++;
        heap[idx] = np++;
        while (idx > 0) {
          const p = (idx - 1) >> 1;
          if (nw[heap[idx]] < nw[heap[p]]) {
            const t = heap[idx]; heap[idx] = heap[p]; heap[p] = t;
            idx = p;
          } else {
            break;
          }
        }
      }

      const stkN = new Int32Array(512);
      const stkD = new Int32Array(512);
      stkN[0] = heap[0];
      stkD[0] = 0;
      let sp = 1;
      while (sp > 0) {
        sp--;
        const node = stkN[sp];
        const depth = stkD[sp];
        const left = nl[node];
        if (left < 0) {
          bits = (bits + nw[node] * depth + nsym[node]) % 1000003;
        } else {
          stkN[sp] = nr[node];
          stkD[sp] = depth + 1;
          sp++;
          stkN[sp] = left;
          stkD[sp] = depth + 1;
          sp++;
        }
      }
    }

    let acc = bits;
    for (let i = 0; i < 256; i++) {
      acc = (acc * 3 + freqs[i]) % 1000003;
    }
    return acc | 0;
  };
};
