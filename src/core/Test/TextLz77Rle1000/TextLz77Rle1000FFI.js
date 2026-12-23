// FP-style native JS implementation; preparation is outside the timed action.

const matchLen = (input, p1, p2, n) => {
  let acc = 0;
  while (acc < 18 && p2 + acc < n && input[p1 + acc] === input[p2 + acc]) {
    acc++;
  }
  return acc;
};

const compress = (input) => {
  const n = input.length;
  const out = [];
  let pos = 0;
  while (pos < n) {
    const winStart = pos > 64 ? pos - 64 : 0;
    let bestDist = 0;
    let bestLen = 0;
    for (let cur = winStart; cur < pos; cur++) {
      const l = matchLen(input, cur, pos, n);
      if (l > bestLen) {
        bestDist = pos - cur;
        bestLen = l;
      }
    }
    if (bestLen >= 3) {
      out.push({ tag: 1, dist: bestDist, len: bestLen });
      pos += bestLen;
    } else {
      out.push({ tag: 0, b: input[pos] });
      pos++;
    }
  }
  return out;
};

const decompress = (tokens) => {
  const out = [];
  for (let i = 0; i < tokens.length; i++) {
    const tok = tokens[i];
    if (tok.tag === 0) {
      out.push(tok.b);
    } else {
      const dist = tok.dist;
      const ln = tok.len;
      for (let k = 0; k < ln; k++) {
        out.push(out[out.length - dist]);
      }
    }
  }
  return out;
};

const checksum = (xs) => xs.reduce((acc, x) => (acc * 31 + x) % 1000003, 0);

export const makeAction = (size) => () => {
  const input = Array.from({ length: size }, (_, i) => {
    const blk = i % 32;
    return blk < 16 ? 65 + (blk % 6) : 65 + ((i * 7 + blk) % 12);
  });

  return (count) => {
    const slice = count === input.length ? input : input.slice(0, count);
    const toks = compress(slice);
    const rt = decompress(toks);
    return (toks.length * 17 + checksum(rt)) % 1000003;
  };
};
