// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const input = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    const blk = i & 31;
    input[i] = blk < 16 ? 65 + (blk % 6) : 65 + ((i * 7 + blk) % 12);
  }

  return (count) => {
    const tIsMatch = new Uint8Array(count);
    const tA = new Int32Array(count);
    const tB = new Int32Array(count);
    let tLen = 0;

    let pos = 0;
    while (pos < count) {
      const start = pos > 64 ? pos - 64 : 0;
      let bestDist = 0;
      let bestLen = 0;
      const first = input[pos];
      let maxL = count - pos;
      if (maxL > 18) maxL = 18;
      for (let cur = start; cur < pos; cur++) {
        if (input[cur] !== first) continue;
        let l = 1;
        while (l < maxL && input[cur + l] === input[pos + l]) {
          l++;
        }
        if (l > bestLen) {
          bestLen = l;
          bestDist = pos - cur;
        }
      }
      if (bestLen >= 3) {
        tIsMatch[tLen] = 1;
        tA[tLen] = bestDist;
        tB[tLen] = bestLen;
        tLen++;
        pos += bestLen;
      } else {
        tIsMatch[tLen] = 0;
        tA[tLen] = first;
        tB[tLen] = 0;
        tLen++;
        pos++;
      }
    }

    const out = new Int32Array(count);
    let outLen = 0;
    for (let i = 0; i < tLen; i++) {
      if (tIsMatch[i] === 0) {
        out[outLen++] = tA[i];
      } else {
        const dist = tA[i];
        const ln = tB[i];
        for (let k = 0; k < ln; k++) {
          out[outLen] = out[outLen - dist];
          outLen++;
        }
      }
    }

    let ck = 0;
    for (let i = 0; i < outLen; i++) {
      ck = (ck * 31 + out[i]) % 1000003;
    }
    return (tLen * 17 + ck) % 1000003;
  };
};
