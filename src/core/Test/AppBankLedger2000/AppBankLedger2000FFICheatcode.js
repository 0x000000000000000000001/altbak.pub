// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const names = new Array(64);
  for (let i = 0; i < 64; i++) {
    names[i] = 'acct_' + i;
  }
  const tKind = new Int32Array(size);
  const tSrc = new Array(size);
  const tDst = new Array(size);
  const tAmt = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    if (i < 64) {
      tKind[i] = 0;
      tSrc[i] = names[i];
      tDst[i] = '';
      tAmt[i] = 500 + ((i * 37) % 500);
    } else {
      const m = i % 5;
      if (m === 0) {
        tKind[i] = 0;
        tSrc[i] = names[(i * 7) & 63];
        tDst[i] = '';
        tAmt[i] = 50 + ((i * 13) % 200);
      } else if (m === 1) {
        tKind[i] = 1;
        tSrc[i] = names[(i * 11) & 63];
        tDst[i] = '';
        tAmt[i] = 30 + ((i * 17) % 300);
      } else {
        tKind[i] = 2;
        tSrc[i] = names[(i * 13 + 3) & 63];
        tDst[i] = names[(i * 29 + 7) & 63];
        tAmt[i] = 20 + ((i * 19) % 180);
      }
    }
  }

  return (count) => {
    const bals = new Map();
    let rej = 0;
    let fees = 0;
    for (let i = 0; i < count; i++) {
      const k = tKind[i];
      if (k === 0) {
        const src = tSrc[i];
        bals.set(src, (bals.get(src) ?? 0) + tAmt[i]);
      } else if (k === 1) {
        const src = tSrc[i];
        const amt = tAmt[i];
        const cur = bals.get(src) ?? 0;
        if (cur < amt) {
          rej++;
        } else {
          bals.set(src, cur - amt);
        }
      } else {
        const amt = tAmt[i];
        let fee = Math.trunc(amt / 50);
        if (fee < 1) fee = 1;
        const src = tSrc[i];
        const dst = tDst[i];
        const curS = bals.get(src) ?? 0;
        if (src === dst || curS < amt + fee) {
          rej++;
        } else {
          bals.set(src, curS - amt - fee);
          bals.set(dst, (bals.get(dst) ?? 0) + amt);
          fees = (fees + fee) % 1000003;
        }
      }
    }
    const keys = Array.from(bals.keys()).sort();
    let bsum = 0;
    for (let i = 0; i < keys.length; i++) {
      bsum = (bsum * 3 + bals.get(keys[i])) % 1000003;
    }
    return (bsum + fees * 7 + rej * 19) % 1000003;
  };
};
