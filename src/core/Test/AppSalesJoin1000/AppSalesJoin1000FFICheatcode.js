// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const pId = new Int32Array(100);
  const pCat = new Int32Array(100);
  const pPrice = new Int32Array(100);
  const pMargin = new Int32Array(100);
  for (let i = 0; i < 100; i++) {
    const cost = 20 + ((i * 19 + 5) % 180);
    const price = cost + 10 + ((i * 13) % 90);
    pId[i] = i;
    pCat[i] = i % 10;
    pPrice[i] = price;
    pMargin[i] = price - cost;
  }
  const sProdId = new Int32Array(size);
  const sRegion = new Int32Array(size);
  const sQty = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    sProdId[i] = (i * 37 + 11) % 120;
    sRegion[i] = (i * 7 + 3) & 7;
    sQty[i] = 1 + ((i * 5) % 12);
  }

  return (count) => {
    const prodMap = new Map();
    for (let i = 0; i < 100; i++) {
      prodMap.set(pId[i], i);
    }

    const groupMap = new Map();
    const groups = [];
    for (let i = 0; i < count; i++) {
      const pi = prodMap.get(sProdId[i]);
      if (pi === undefined) continue;
      const reg = sRegion[i];
      const cat = pCat[pi];
      const gk = reg * 4294967296 + (cat >>> 0);
      const q = sQty[i];
      const rev = q * pPrice[pi];
      const prof = q * pMargin[pi];
      const g = groupMap.get(gk);
      if (g !== undefined) {
        g.rev += rev;
        g.prof += prof;
        g.units += q;
      } else {
        const ng = { reg, cat, rev, prof, units: q };
        groupMap.set(gk, ng);
        groups.push(ng);
      }
    }

    groups.sort((a, b) => b.prof - a.prof || a.reg - b.reg || a.cat - b.cat);
    let acc = 0;
    for (let i = 0; i < groups.length; i++) {
      const g = groups[i];
      acc = (acc * 31 + g.rev + g.prof * 3 + g.units) % 1000003;
    }
    return acc;
  };
};
