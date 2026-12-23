// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const oIsBuy = new Uint8Array(size);
  const oPrice = new Int32Array(size);
  const oQty = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    oIsBuy[i] = (i & 1) === 0 ? 1 : 0;
    oPrice[i] = 95 + ((i * 17 + 3) % 20);
    oQty[i] = 1 + ((i * 7 + 2) % 15);
  }

  return (count) => {
    // bidPrices kept sorted ascending (best bid at bidN - 1)
    // askPrices kept sorted descending (best ask at askN - 1)
    const bidPrices = [];
    let bidN = 0;
    const bidLevels = new Map();

    const askPrices = [];
    let askN = 0;
    const askLevels = new Map();

    let vol = 0;
    let turn = 0;

    for (let i = 0; i < count; i++) {
      const price = oPrice[i];
      let rem = oQty[i];
      if (oIsBuy[i] === 1) {
        while (rem > 0 && askN > 0) {
          const ap = askPrices[askN - 1];
          if (ap > price) break;
          let filled = 0;
          const lvl = askLevels.get(ap);
          const qArr = lvl.q;
          let h = lvl.h;
          const t = lvl.t;
          while (rem > 0 && h < t) {
            const q = qArr[h];
            if (q <= rem) {
              rem -= q;
              filled += q;
              h++;
            } else {
              qArr[h] = q - rem;
              filled += rem;
              rem = 0;
            }
          }
          if (h >= t) {
            askLevels.delete(ap);
            askN--;
          } else {
            lvl.h = h;
          }
          vol = (vol + filled) % 1000003;
          turn = (turn + filled * ap) % 1000003;
        }
        if (rem > 0) {
          const lvl = bidLevels.get(price);
          if (lvl !== undefined) {
            lvl.q[lvl.t++] = rem;
          } else {
            bidLevels.set(price, { q: [rem], h: 0, t: 1 });
            let j = bidN - 1;
            while (j >= 0 && bidPrices[j] > price) {
              bidPrices[j + 1] = bidPrices[j];
              j--;
            }
            bidPrices[j + 1] = price;
            bidN++;
          }
        }
      } else {
        while (rem > 0 && bidN > 0) {
          const bp = bidPrices[bidN - 1];
          if (bp < price) break;
          let filled = 0;
          const lvl = bidLevels.get(bp);
          const qArr = lvl.q;
          let h = lvl.h;
          const t = lvl.t;
          while (rem > 0 && h < t) {
            const q = qArr[h];
            if (q <= rem) {
              rem -= q;
              filled += q;
              h++;
            } else {
              qArr[h] = q - rem;
              filled += rem;
              rem = 0;
            }
          }
          if (h >= t) {
            bidLevels.delete(bp);
            bidN--;
          } else {
            lvl.h = h;
          }
          vol = (vol + filled) % 1000003;
          turn = (turn + filled * bp) % 1000003;
        }
        if (rem > 0) {
          const lvl = askLevels.get(price);
          if (lvl !== undefined) {
            lvl.q[lvl.t++] = rem;
          } else {
            askLevels.set(price, { q: [rem], h: 0, t: 1 });
            let j = askN - 1;
            while (j >= 0 && askPrices[j] < price) {
              askPrices[j + 1] = askPrices[j];
              j--;
            }
            askPrices[j + 1] = price;
            askN++;
          }
        }
      }
    }

    let bc = 0;
    for (let k = 0; k < bidN; k++) {
      const lvl = bidLevels.get(bidPrices[k]);
      bc += lvl.t - lvl.h;
    }
    let ac = 0;
    for (let k = 0; k < askN; k++) {
      const lvl = askLevels.get(askPrices[k]);
      ac += lvl.t - lvl.h;
    }
    return (turn + vol * 7 + bc * 13 + ac * 19) % 1000003;
  };
};
