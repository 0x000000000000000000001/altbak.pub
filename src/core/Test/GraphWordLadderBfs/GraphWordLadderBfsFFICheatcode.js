// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const alpha = new Uint8Array([97, 98, 99, 100]); // 'a', 'b', 'c', 'd'
  const n0 = size > 0 ? size | 0 : 0;
  const tmp = [];
  for (let i = 0; i < n0; i++) {
    if (((i * 7 + 3) % 10) < 7 || i === 0 || i === n0 - 1) {
      tmp.push(
        alpha[(i >> 6) & 3],
        alpha[(i >> 4) & 3],
        alpha[(i >> 2) & 3],
        alpha[i & 3]
      );
    }
  }
  const totalWords = tmp.length >> 2;
  const words = new Uint8Array(tmp);

  const hash4 = (b0, b1, b2, b3) => {
    let h = 2166136261;
    h = Math.imul(h ^ b0, 16777619);
    h = Math.imul(h ^ b1, 16777619);
    h = Math.imul(h ^ b2, 16777619);
    h = Math.imul(h ^ b3, 16777619);
    return h >>> 0;
  };

  return (count) => {
    if (count <= 0) return 0;
    const nw = count < totalWords ? count | 0 : totalWords;
    if (nw === 0) return 0;

    let htCap = 512;
    while (htCap < nw * 2) htCap <<= 1;
    const mask = htCap - 1;
    const htIdx = new Int32Array(htCap);
    htIdx.fill(-1);
    const dist = new Int32Array(nw);
    dist.fill(-1);

    for (let i = 0; i < nw; i++) {
      const off = i << 2;
      let slot = hash4(words[off], words[off + 1], words[off + 2], words[off + 3]) & mask;
      while (htIdx[slot] !== -1) {
        slot = (slot + 1) & mask;
      }
      htIdx[slot] = i;
    }

    const q = new Int32Array(nw);
    let qh = 0;
    let qt = 0;
    {
      let slot = hash4(97, 97, 97, 97) & mask;
      while (htIdx[slot] !== -1) {
        const v = htIdx[slot];
        const off = v << 2;
        if (words[off] === 97 && words[off + 1] === 97 && words[off + 2] === 97 && words[off + 3] === 97) {
          dist[v] = 0;
          q[qt++] = v;
          break;
        }
        slot = (slot + 1) & mask;
      }
    }

    const cand = new Uint8Array(4);
    while (qh < qt) {
      const u = q[qh++];
      const uOff = u << 2;
      cand[0] = words[uOff];
      cand[1] = words[uOff + 1];
      cand[2] = words[uOff + 2];
      cand[3] = words[uOff + 3];
      const nextD = dist[u] + 1;

      for (let pos = 0; pos < 4; pos++) {
        const orig = cand[pos];
        for (let c = 0; c < 4; c++) {
          const ch = alpha[c];
          if (ch === orig) continue;
          cand[pos] = ch;
          let slot = hash4(cand[0], cand[1], cand[2], cand[3]) & mask;
          while (htIdx[slot] !== -1) {
            const v = htIdx[slot];
            const vOff = v << 2;
            if (
              words[vOff] === cand[0] &&
              words[vOff + 1] === cand[1] &&
              words[vOff + 2] === cand[2] &&
              words[vOff + 3] === cand[3]
            ) {
              if (dist[v] < 0) {
                dist[v] = nextD;
                q[qt++] = v;
              }
              break;
            }
            slot = (slot + 1) & mask;
          }
        }
        cand[pos] = orig;
      }
    }

    let total = 0;
    for (let i = 0; i < nw; i++) {
      if (dist[i] >= 0) {
        total = (total * 31 + dist[i] + 1) % 1000003;
      }
    }
    return total | 0;
  };
};
