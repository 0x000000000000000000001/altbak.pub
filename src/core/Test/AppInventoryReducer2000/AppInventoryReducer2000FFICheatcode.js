// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const aTag = new Int32Array(size);
  const aA = new Int32Array(size);
  const aB = new Int32Array(size);
  const aC = new Int32Array(size);
  const aD = new Int32Array(size);
  const aS = new Array(size);
  for (let i = 0; i < size; i++) {
    if (i < 64) {
      aTag[i] = 0;
      aA[i] = i;
      aB[i] = 100 + ((i * 37) % 900);
      aC[i] = i % 6;
      aD[i] = i & 15;
      aS[i] = 'sku_' + i;
    } else {
      const sku = (i * 23 + 7) & 63;
      const m = i % 10;
      if (m === 0) {
        aTag[i] = 1;
        aA[i] = sku;
        aB[i] = 1 + (i % 12);
      } else if (m === 1) {
        aTag[i] = 2;
        aA[i] = sku;
        aB[i] = 1 + (i % 7);
      } else if (m === 2) {
        aTag[i] = 3;
        aA[i] = sku;
        aB[i] = 1 + (i % 5);
      } else if (m === 3) {
        aTag[i] = 4;
        aA[i] = sku;
        aB[i] = 1 + (i & 3);
      } else if (m === 4) {
        aTag[i] = 5;
        aA[i] = sku;
        aB[i] = 120 + ((i * 19) % 800);
      } else if (m === 5) {
        aTag[i] = 6;
        aA[i] = sku;
        aB[i] = (i * 5) & 15;
      } else if (m === 6) {
        aTag[i] = 7;
        aA[i] = sku;
        aS[i] = 'rn_' + (i % 31);
      } else if (m === 7) {
        aTag[i] = 2;
        aA[i] = sku;
        aB[i] = 2;
      } else if (m === 8) {
        if (i % 40 === 8) {
          aTag[i] = 8;
          aA[i] = i % 6;
          aB[i] = 5;
        } else {
          aTag[i] = 1;
          aA[i] = sku;
          aB[i] = 3;
        }
      } else {
        aTag[i] = 9;
        aA[i] = i % 97;
      }
    }
  }

  return (count) => {
    const skuToIdx = new Map();
    const skus = [];
    const qty = [];
    const res = [];
    const price = [];
    const bin = [];
    const cat = [];
    const name = [];
    let itemCount = 0;
    let rev = 0;
    let aud = 0;

    for (let i = 0; i < count; i++) {
      const t = aTag[i];
      if (t === 0) {
        const k = aA[i];
        let idx = skuToIdx.get(k);
        if (idx === undefined) {
          idx = itemCount++;
          skuToIdx.set(k, idx);
          skus[idx] = k;
        }
        qty[idx] = 10;
        res[idx] = 0;
        price[idx] = aB[i];
        cat[idx] = aC[i];
        bin[idx] = aD[i];
        name[idx] = aS[i];
      } else if (t === 1) {
        const idx = skuToIdx.get(aA[i]);
        if (idx !== undefined) qty[idx] += aB[i];
      } else if (t === 2) {
        const idx = skuToIdx.get(aA[i]);
        if (idx !== undefined) {
          const avail = qty[idx] - res[idx];
          const sold = avail < aB[i] ? avail : aB[i];
          if (sold > 0) {
            qty[idx] -= sold;
            rev = (rev + sold * price[idx]) % 1000003;
          }
        }
      } else if (t === 3) {
        const idx = skuToIdx.get(aA[i]);
        if (idx !== undefined) {
          const av = qty[idx] - res[idx];
          const d = aB[i];
          res[idx] += d < av ? d : av;
        }
      } else if (t === 4) {
        const idx = skuToIdx.get(aA[i]);
        if (idx !== undefined) {
          const r = res[idx];
          const d = aB[i];
          res[idx] -= d < r ? d : r;
        }
      } else if (t === 5) {
        const idx = skuToIdx.get(aA[i]);
        if (idx !== undefined) price[idx] = aB[i];
      } else if (t === 6) {
        const idx = skuToIdx.get(aA[i]);
        if (idx !== undefined) bin[idx] = aB[i];
      } else if (t === 7) {
        const idx = skuToIdx.get(aA[i]);
        if (idx !== undefined) name[idx] = aS[i];
      } else if (t === 8) {
        const targetCat = aA[i];
        const mult = 100 - aB[i];
        for (let j = 0; j < itemCount; j++) {
          if (cat[j] === targetCat) {
            const np = Math.trunc((price[j] * mult) / 100);
            price[j] = np < 10 ? 10 : np;
          }
        }
      } else {
        aud = (aud + aA[i] + itemCount) % 1000003;
      }
    }

    const order = new Array(itemCount);
    for (let j = 0; j < itemCount; j++) order[j] = j;
    order.sort((x, y) => skus[x] - skus[y]);
    let sh = 0;
    for (let j = 0; j < itemCount; j++) {
      const idx = order[j];
      sh = (sh * 7 + qty[idx] * 3 + res[idx] + price[idx] + bin[idx]) % 1000003;
    }
    return (rev + aud * 13 + sh) % 1000003;
  };
};
