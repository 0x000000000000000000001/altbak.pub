// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const wordOff = new Int32Array(n0);
  const wordLen = new Uint8Array(n0);
  let totalChars = 0;
  for (let i = 0; i < n0; i++) {
    wordOff[i] = totalChars;
    const wlen = 4 + (i % 5);
    wordLen[i] = wlen;
    totalChars += wlen;
  }
  const wordData = new Uint8Array(totalChars);
  for (let i = 0; i < n0; i++) {
    const off = wordOff[i];
    const wlen = wordLen[i];
    for (let j = 0; j < wlen; j++) {
      wordData[off + j] = (i * (j + 3) + j * 5 + 1) % 8;
    }
  }

  return (count) => {
    const lim = count < 0 ? 0 : (count > n0 ? n0 : count | 0);
    // Node 0 is root and allocated children start at 1, so 0 denotes empty slot.
    const maxNodes = lim * 8 + 1;
    const children = new Int32Array(maxNodes * 8);
    const counts = new Int32Array(maxNodes);
    let nextNode = 1;

    for (let i = 0; i < lim; i++) {
      let node = 0;
      const off = wordOff[i];
      const end = off + wordLen[i];
      for (let p = off; p < end; p++) {
        const slot = (node << 3) | wordData[p];
        let nxt = children[slot];
        if (nxt === 0) {
          nxt = nextNode++;
          children[slot] = nxt;
          counts[nxt] = 1;
        } else {
          counts[nxt]++;
        }
        node = nxt;
      }
    }

    let acc = 0;
    for (let i = 0; i < lim; i++) {
      let node = 0;
      let s = 0;
      const off = wordOff[i];
      const end = off + wordLen[i];
      for (let p = off; p < end; p++) {
        const nxt = children[(node << 3) | wordData[p]];
        if (nxt === 0) break;
        s += counts[nxt];
        node = nxt;
      }
      acc = (acc * 7 + s) % 1000003;
    }
    return acc | 0;
  };
};
