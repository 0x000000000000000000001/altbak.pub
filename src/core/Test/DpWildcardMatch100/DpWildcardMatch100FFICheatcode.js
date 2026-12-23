// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n = size > 0 ? size | 0 : 0;
  const txts = new Array(n);
  const pats = new Array(n);
  for (let s = 0; s < n; s++) {
    const txt = new Uint8Array(100);
    for (let i = 0; i < 100; i++) {
      txt[i] = 2 + ((i * 3 + s) % 4);
    }
    const pat = new Uint8Array(66);
    for (let j = 0; j < 66; j++) {
      if (j === 65 || j % 11 === 0) {
        pat[j] = 0;
      } else if (j % 7 === 0) {
        pat[j] = 1;
      } else {
        const extra = s % 3 === 0 && j === 50 ? 1 : 0;
        pat[j] = 2 + ((j * 3 + s + extra) % 4);
      }
    }
    txts[s] = txt;
    pats[s] = pat;
  }

  return (count) => {
    const k = count < 0 ? 0 : (count > n ? n : count | 0);
    let acc = 0;
    let prev = new Uint8Array(67);
    let curr = new Uint8Array(67);
    for (let s = 0; s < k; s++) {
      const t = txts[s];
      const p = pats[s];
      prev.fill(0);
      curr.fill(0);
      prev[0] = 1;
      for (let j = 1; j <= 66 && p[j - 1] === 0; j++) {
        prev[j] = 1;
      }
      for (let i = 1; i <= 100; i++) {
        curr[0] = 0;
        const tc = t[i - 1];
        let left = 0;
        for (let j = 1; j <= 66; j++) {
          const pc = p[j - 1];
          let ok;
          if (pc === 0) {
            ok = prev[j] | left;
          } else if (pc === 1 || pc === tc) {
            ok = prev[j - 1];
          } else {
            ok = 0;
          }
          curr[j] = ok;
          left = ok;
        }
        const tmp = prev;
        prev = curr;
        curr = tmp;
      }
      acc = (acc * 2 + (prev[66] ? 1 : 0)) | 0;
    }
    return acc;
  };
};
