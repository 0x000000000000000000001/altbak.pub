// FP-style native implementation; preparation is outside the timed action.
const mkVal = i => {
  switch (i % 6) {
    case 0: return { tag: 0 };
    case 1: return { tag: 1, b: i % 2 === 0 };
    case 2: return { tag: 2, a: i * 7 };
    case 3: return { tag: 3, s: "str_" + (i % 31) };
    case 4: return { tag: 4, a: i, s: "p_" + (i % 19) };
    default: return { tag: 5, a: i, s: "n_" + (i % 23), c: i * 3 };
  }
};
const cmpVal = (x, y) => {
  if (x.tag !== y.tag) return x.tag < y.tag ? -1 : 1;
  switch (x.tag) {
    case 0: return 0;
    case 1: return x.b === y.b ? 0 : (x.b ? 1 : -1);
    case 2: return x.a < y.a ? -1 : x.a > y.a ? 1 : 0;
    case 3: return x.s < y.s ? -1 : x.s > y.s ? 1 : 0;
    case 4: return x.a !== y.a ? (x.a < y.a ? -1 : 1) : (x.s < y.s ? -1 : x.s > y.s ? 1 : 0);
    default: return x.a !== y.a ? (x.a < y.a ? -1 : 1) : x.s !== y.s ? (x.s < y.s ? -1 : 1) : (x.c < y.c ? -1 : x.c > y.c ? 1 : 0);
  }
};
const showVal = x => {
  switch (x.tag) {
    case 0: return "GNull";
    case 1: return `(GBool ${x.b})`;
    case 2: return `(GInt ${x.a})`;
    case 3: return `(GStr "${x.s}")`;
    case 4: return `(GPair ${x.a} "${x.s}")`;
    default: return `(GNode ${x.a} "${x.s}" ${x.c})`;
  }
};
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => mkVal(i));
  return count => {
    let acc = 0;
    for (let i = 0; i + 1 < count; i++) {
      const a = xs[i], b = xs[i + 1];
      const c = cmpVal(a, b);
      const eqBit = c === 0 ? 1 : 0;
      const cmpBit = c < 0 ? 2 : c === 0 ? 3 : 5;
      const showLen = i % 4 === 0 ? showVal(a).length : 0;
      acc = (acc + eqBit + cmpBit + showLen) % 1000003;
    }
    return acc;
  };
};
