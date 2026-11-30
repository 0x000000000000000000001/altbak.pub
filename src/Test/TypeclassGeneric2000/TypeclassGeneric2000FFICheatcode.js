// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = new Array(size);
  for (let i = 0; i < size; i++) {
    const t = i % 6;
    if (t === 0) xs[i] = { tag: 0, a: 0, b: false, s: "", c: 0 };
    else if (t === 1) xs[i] = { tag: 1, a: 0, b: (i & 1) === 0, s: "", c: 0 };
    else if (t === 2) xs[i] = { tag: 2, a: i * 7, b: false, s: "", c: 0 };
    else if (t === 3) xs[i] = { tag: 3, a: 0, b: false, s: "str_" + (i % 31), c: 0 };
    else if (t === 4) xs[i] = { tag: 4, a: i, b: false, s: "p_" + (i % 19), c: 0 };
    else xs[i] = { tag: 5, a: i, b: false, s: "n_" + (i % 23), c: i * 3 };
  }
  return count => {
    let acc = 0;
    for (let i = 0; i + 1 < count; i++) {
      const x = xs[i], y = xs[i + 1];
      let c = x.tag - y.tag;
      if (c === 0) {
        if (x.tag === 1) c = (x.b ? 1 : 0) - (y.b ? 1 : 0);
        else if (x.tag === 2) c = x.a - y.a;
        else if (x.tag === 3) c = x.s < y.s ? -1 : x.s > y.s ? 1 : 0;
        else if (x.tag === 4) c = x.a !== y.a ? x.a - y.a : (x.s < y.s ? -1 : x.s > y.s ? 1 : 0);
        else if (x.tag === 5) c = x.a !== y.a ? x.a - y.a : x.s !== y.s ? (x.s < y.s ? -1 : 1) : x.c - y.c;
      }
      const eqBit = c === 0 ? 1 : 0;
      const cmpBit = c < 0 ? 2 : c === 0 ? 3 : 5;
      let showLen = 0;
      if ((i & 3) === 0) {
        if (x.tag === 0) showLen = 5;
        else if (x.tag === 1) showLen = `(GBool ${x.b})`.length;
        else if (x.tag === 2) showLen = `(GInt ${x.a})`.length;
        else if (x.tag === 3) showLen = `(GStr "${x.s}")`.length;
        else if (x.tag === 4) showLen = `(GPair ${x.a} "${x.s}")`.length;
        else showLen = `(GNode ${x.a} "${x.s}" ${x.c})`.length;
      }
      acc = (acc + eqBit + cmpBit + showLen) % 1000003;
    }
    return acc;
  };
};
