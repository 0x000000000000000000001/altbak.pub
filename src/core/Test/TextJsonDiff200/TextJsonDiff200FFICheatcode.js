// Imperative native JS implementation; preparation is outside the timed action.

const makeObj = (variant, i) => {
  const tagStr = variant === 1 && i % 6 === 0 ? 'new' : 'old';
  const ver = variant === 1 && i % 4 === 0 ? 2 : 1;
  const metaKeys = ['tag', 'ver'];
  const metaVals = [
    [3, tagStr],
    [2, ver],
  ];

  const keys = [];
  const vals = [];
  if (variant === 1 && i % 13 === 0) {
    keys.push('extra');
    vals.push([2, i + 1]);
  }
  const flagAdd = i % 9 === 0 ? 1 : 0;
  keys.push('flag');
  vals.push([1, ((i + variant * flagAdd) & 1) === 0 ? 1 : 0]);
  keys.push('id');
  vals.push([2, i]);
  if (variant === 0 && i % 11 === 0) {
    keys.push('legacy');
    vals.push([0, 0]);
  }
  keys.push('meta');
  vals.push([4, [metaKeys, metaVals]]);
  const scoreAdd = i % 5 === 0 ? 7 : 0;
  keys.push('score');
  vals.push([2, (i * 13 + variant * scoreAdd) % 500]);
  return [keys, vals];
};

const jvalEq = (a, b) => {
  const t = a[0];
  if (t !== b[0]) return false;
  if (t === 0) return true;
  if (t <= 3) return a[1] === b[1];
  const ak = a[1][0];
  const bk = b[1][0];
  const n = ak.length;
  if (n !== bk.length) return false;
  const av = a[1][1];
  const bv = b[1][1];
  for (let i = 0; i < n; i++) {
    if (ak[i] !== bk[i] || !jvalEq(av[i], bv[i])) return false;
  }
  return true;
};

const lookupIdx = (keys, n, key) => {
  let lo = 0;
  let hi = n - 1;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    const mk = keys[mid];
    if (mk === key) return mid;
    if (mk < key) lo = mid + 1;
    else hi = mid - 1;
  }
  return -1;
};

export const makeAction = (size) => () => {
  const lefts = new Array(size);
  const rights = new Array(size);
  for (let i = 0; i < size; i++) {
    lefts[i] = makeObj(0, i);
    rights[i] = makeObj(1, i);
  }

  return (count) => {
    const pTag = [];
    const pVtag = [];
    const pViv = [];
    const pSub = [];
    const pNsub = [];
    let pLen = 0;

    const diffObj = (aObj, bObj) => {
      const ak = aObj[0];
      const av = aObj[1];
      const an = ak.length;
      const bk = bObj[0];
      const bv = bObj[1];
      const bn = bk.length;

      const tTag = [];
      const tVtag = [];
      const tViv = [];
      const tSub = [];
      const tNsub = [];
      let nt = 0;

      for (let i = 0; i < an; i++) {
        const k = ak[i];
        const bi = lookupIdx(bk, bn, k);
        if (bi < 0) {
          tTag[nt] = 1;
          tVtag[nt] = 0;
          tViv[nt] = 0;
          tSub[nt] = 0;
          tNsub[nt] = 0;
          nt++;
        } else {
          const va = av[i];
          const vb = bv[bi];
          if (!jvalEq(va, vb)) {
            if (va[0] === 4 && vb[0] === 4) {
              const res = diffObj(va[1], vb[1]);
              if (res[1] > 0) {
                tTag[nt] = 3;
                tVtag[nt] = 0;
                tViv[nt] = 0;
                tSub[nt] = res[0];
                tNsub[nt] = res[1];
                nt++;
              }
            } else {
              tTag[nt] = 2;
              tVtag[nt] = vb[0];
              tViv[nt] = vb[0] === 1 || vb[0] === 2 ? vb[1] : 0;
              tSub[nt] = 0;
              tNsub[nt] = 0;
              nt++;
            }
          }
        }
      }
      for (let i = 0; i < bn; i++) {
        if (lookupIdx(ak, an, bk[i]) < 0) {
          tTag[nt] = 0;
          tVtag[nt] = 0;
          tViv[nt] = 0;
          tSub[nt] = 0;
          tNsub[nt] = 0;
          nt++;
        }
      }
      const start = pLen;
      for (let i = 0; i < nt; i++) {
        pTag[pLen] = tTag[i];
        pVtag[pLen] = tVtag[i];
        pViv[pLen] = tViv[i];
        pSub[pLen] = tSub[i];
        pNsub[pLen] = tNsub[i];
        pLen++;
      }
      return [start, nt];
    };

    const scorePatch = (idx) => {
      const t = pTag[idx];
      if (t === 0) return 3;
      if (t === 1) return 5;
      if (t === 2) {
        const vt = pVtag[idx];
        if (vt === 2) {
          let r = pViv[idx] % 19;
          if (r < 0) r += 19;
          return 7 + r;
        }
        if (vt === 1) return pViv[idx] !== 0 ? 11 : 13;
        return 17;
      }
      let acc = 1;
      const sub = pSub[idx];
      const end = sub + pNsub[idx];
      for (let j = sub; j < end; j++) {
        acc = (acc * 3 + scorePatch(j)) % 1000003;
      }
      return acc;
    };

    let total = 0;
    for (let i = 0; i < count; i++) {
      pLen = 0;
      const res = diffObj(lefts[i], rights[i]);
      const start = res[0];
      const end = start + res[1];
      for (let k = start; k < end; k++) {
        total = (total * 7 + scorePatch(k)) % 1000003;
      }
    }
    return total;
  };
};
