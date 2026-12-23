// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const opIsPut = new Uint8Array(n0);
  const opK = new Int32Array(n0);
  const opV = new Int32Array(n0);
  for (let i = 0; i < n0; i++) {
    opIsPut[i] = i % 3 === 0 ? 1 : 0;
    opK[i] = (i * 29 + 7) % 180;
    opV[i] = (i * 13 + 3) % 997;
  }

  const hashKey = (k) => {
    let x = k >>> 0;
    x = Math.imul((x >>> 16) ^ x, 0x45d9f3b) >>> 0;
    return ((x >>> 16) ^ x) >>> 0;
  };

  return (count) => {
    const lim = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    const itemK = new Int32Array(128);
    const itemV = new Int32Array(128);
    const itemFreq = new Int32Array(128);
    const itemTick = new Int32Array(128);
    const itemSlot = new Uint16Array(128);
    const htKey = new Int32Array(512);
    const htPos = new Int16Array(512);
    htPos.fill(-1);

    const swapItems = (a, b) => {
      let t = itemK[a]; itemK[a] = itemK[b]; itemK[b] = t;
      t = itemV[a]; itemV[a] = itemV[b]; itemV[b] = t;
      t = itemFreq[a]; itemFreq[a] = itemFreq[b]; itemFreq[b] = t;
      t = itemTick[a]; itemTick[a] = itemTick[b]; itemTick[b] = t;
      const ts = itemSlot[a]; itemSlot[a] = itemSlot[b]; itemSlot[b] = ts;
      htPos[itemSlot[a]] = a;
      htPos[itemSlot[b]] = b;
    };

    const less = (a, b) =>
      itemFreq[a] < itemFreq[b] || (itemFreq[a] === itemFreq[b] && itemTick[a] < itemTick[b]);

    const siftDown = (sz, start) => {
      let i = start;
      for (;;) {
        const l = (i << 1) + 1;
        if (l >= sz) break;
        let s = l;
        const r = l + 1;
        if (r < sz && less(r, l)) s = r;
        if (less(s, i)) {
          swapItems(i, s);
          i = s;
        } else {
          break;
        }
      }
    };

    const siftUp = (start) => {
      let i = start;
      while (i > 0) {
        const p = (i - 1) >> 1;
        if (less(i, p)) {
          swapItems(i, p);
          i = p;
        } else {
          break;
        }
      }
    };

    let sz = 0;
    let clk = 0;
    let acc = 0;

    for (let i = 0; i < lim; i++) {
      const k = opK[i];
      let s = hashKey(k) & 511;
      let found = -1;
      while (htPos[s] !== -1) {
        if (htKey[s] === k) {
          found = htPos[s];
          break;
        }
        s = (s + 1) & 511;
      }

      if (!opIsPut[i]) {
        if (found < 0) {
          acc = (acc * 5 + 1) % 1000003;
          continue;
        }
        acc = (acc * 5 + itemV[found]) % 1000003;
        clk++;
        itemFreq[found]++;
        itemTick[found] = clk;
        siftDown(sz, found);
      } else {
        clk++;
        const v = opV[i];
        if (found >= 0) {
          itemV[found] = v;
          itemFreq[found]++;
          itemTick[found] = clk;
          siftDown(sz, found);
        } else if (sz >= 128) {
          // Backward-shift delete evicted root from hash table.
          let d = itemSlot[0];
          let j = (d + 1) & 511;
          while (htPos[j] !== -1) {
            const h = hashKey(htKey[j]) & 511;
            if (((j - h) & 511) >= ((j - d) & 511)) {
              htKey[d] = htKey[j];
              const pos = htPos[j];
              htPos[d] = pos;
              itemSlot[pos] = d;
              d = j;
            }
            j = (j + 1) & 511;
          }
          htPos[d] = -1;

          let ins = hashKey(k) & 511;
          while (htPos[ins] !== -1) {
            ins = (ins + 1) & 511;
          }
          itemK[0] = k;
          itemV[0] = v;
          itemFreq[0] = 1;
          itemTick[0] = clk;
          itemSlot[0] = ins;
          htKey[ins] = k;
          htPos[ins] = 0;
          siftDown(sz, 0);
        } else {
          const idx = sz++;
          itemK[idx] = k;
          itemV[idx] = v;
          itemFreq[idx] = 1;
          itemTick[idx] = clk;
          itemSlot[idx] = s;
          htKey[s] = k;
          htPos[s] = idx;
          siftUp(idx);
        }
      }
    }
    return acc | 0;
  };
};
