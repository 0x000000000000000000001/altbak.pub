// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const opIsPut = new Uint8Array(n0);
  const opK = new Int32Array(n0);
  const opV = new Int32Array(n0);
  for (let i = 0; i < n0; i++) {
    opIsPut[i] = i % 3 === 0 ? 1 : 0;
    opK[i] = (i * 37 + 13) % 192;
    opV[i] = (i * 11 + 5) % 997;
  }

  const hashKey = (k) => {
    let x = k >>> 0;
    x = Math.imul((x >>> 16) ^ x, 0x45d9f3b) >>> 0;
    return ((x >>> 16) ^ x) >>> 0;
  };

  return (count) => {
    const lim = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    const nodeK = new Int32Array(128);
    const nodeV = new Int32Array(128);
    const nodePrev = new Int16Array(128);
    const nodeNext = new Int16Array(128);
    const htKey = new Int32Array(512);
    const htNode = new Int16Array(512);
    htNode.fill(-1);

    let head = -1;
    let tail = -1;
    let sz = 0;
    let acc = 0;

    for (let i = 0; i < lim; i++) {
      const k = opK[i];
      let s = hashKey(k) & 511;
      let found = -1;
      while (htNode[s] !== -1) {
        if (htKey[s] === k) {
          found = htNode[s];
          break;
        }
        s = (s + 1) & 511;
      }

      if (!opIsPut[i]) {
        if (found < 0) {
          acc = (acc * 3 + 1) % 1000003;
          continue;
        }
        acc = (acc * 3 + nodeV[found]) % 1000003;
        if (found !== head) {
          const p = nodePrev[found];
          const nx = nodeNext[found];
          if (p >= 0) nodeNext[p] = nx;
          if (nx >= 0) nodePrev[nx] = p;
          if (found === tail) tail = p;
          nodePrev[found] = -1;
          nodeNext[found] = head;
          if (head >= 0) nodePrev[head] = found;
          head = found;
        }
      } else {
        const v = opV[i];
        if (found >= 0) {
          nodeV[found] = v;
          if (found !== head) {
            const p = nodePrev[found];
            const nx = nodeNext[found];
            if (p >= 0) nodeNext[p] = nx;
            if (nx >= 0) nodePrev[nx] = p;
            if (found === tail) tail = p;
            nodePrev[found] = -1;
            nodeNext[found] = head;
            if (head >= 0) nodePrev[head] = found;
            head = found;
          }
        } else {
          let idx;
          let ins = s;
          if (sz < 128) {
            idx = sz++;
          } else {
            idx = tail;
            // Backward-shift delete evicted key from hash table.
            const evictK = nodeK[idx];
            let es = hashKey(evictK) & 511;
            while (htNode[es] !== -1) {
              if (htNode[es] === idx) {
                let d = es;
                let j = (d + 1) & 511;
                while (htNode[j] !== -1) {
                  const h = hashKey(htKey[j]) & 511;
                  if (((j - h) & 511) >= ((j - d) & 511)) {
                    htKey[d] = htKey[j];
                    htNode[d] = htNode[j];
                    d = j;
                  }
                  j = (j + 1) & 511;
                }
                htNode[d] = -1;
                break;
              }
              es = (es + 1) & 511;
            }
            tail = nodePrev[idx];
            if (tail >= 0) {
              nodeNext[tail] = -1;
            } else {
              head = -1;
            }
            ins = hashKey(k) & 511;
            while (htNode[ins] !== -1) {
              ins = (ins + 1) & 511;
            }
          }
          nodeK[idx] = k;
          nodeV[idx] = v;
          nodePrev[idx] = -1;
          nodeNext[idx] = head;
          if (head >= 0) {
            nodePrev[head] = idx;
          } else {
            tail = idx;
          }
          head = idx;
          htKey[ins] = k;
          htNode[ins] = idx;
        }
      }
    }
    return acc | 0;
  };
};
