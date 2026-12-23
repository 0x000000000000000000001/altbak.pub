// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => {
  const initBases = new Int32Array(6);
  const initTaxes = new Int32Array(6);
  const initQtys = new Int32Array(6);
  for (let j = 0; j < 6; j++) {
    const k = j + 1;
    initBases[j] = 50 + k * 17;
    initTaxes[j] = (k * 7 + 3) % 41;
    initQtys[j] = (k % 5) + 1;
  }
  const initRegion = 7;
  const initPriority = 3;
  const initHasPrimary = true;
  const initPrimaryBase = 50;
  const initPrimaryDiscTag = 2;
  const initPrimaryDiscVal = 10;

  return (n) => {
    const bases = new Int32Array(initBases);
    const taxes = new Int32Array(initTaxes);
    const qtys = initQtys;
    let region = initRegion;
    let priority = initPriority;
    const hasPrimary = initHasPrimary;
    let pBaseVal = initPrimaryBase;
    const pDiscTag = initPrimaryDiscTag;
    let pDiscVal = initPrimaryDiscVal;
    const tmpTax = new Int32Array(6);
    let acc = 0;

    for (let i = 0; i < n; i++) {
      priority = (priority + i * 3 + 1) % 1009;
      region = (priority + i) % 97;
      if (hasPrimary) {
        pBaseVal = (pBaseVal + region + 7) % 1000003;
        if (pDiscTag === 2) {
          pDiscVal = (pDiscVal + 5) % 251;
        }
      }
      const flatVal = hasPrimary && pDiscTag === 2 ? pDiscVal : 0;
      for (let j = 0; j < 6; j++) {
        bases[j] = (bases[j] + flatVal + 1) % 1000003;
      }
      let ok = true;
      const checkFail = (i & 15) === 15;
      for (let j = 0; j < 6; j++) {
        const t = taxes[j];
        if (checkFail && t % 5 === 0) {
          ok = false;
          break;
        }
        tmpTax[j] = (t + 1) % 503;
      }
      if (ok) {
        for (let j = 0; j < 6; j++) {
          taxes[j] = tmpTax[j];
        }
      }
      let baseSum = 0;
      let qtySum = 0;
      for (let j = 0; j < 6; j++) {
        baseSum += bases[j];
        qtySum += qtys[j];
      }
      const pBase = hasPrimary ? pBaseVal : 0;
      acc = (acc + baseSum + qtySum * 3 + pBase + priority + flatVal) % 1000003;
    }
    return acc;
  };
};
