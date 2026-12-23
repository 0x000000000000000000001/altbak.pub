// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => (length) => {
  let acc = 0;
  for (let r = 0; r < 40; r++) {
    let sum = 0;
    let count = 0;
    let wIdx = 0;
    let wAcc = 0;
    let empty = true;
    let lo = 0;
    let hi = 0;
    for (let k = 0; k < length; k++) {
      const v = (k * 13 + acc + 7) % 1009;
      if (v % 3 === 0 || v % 7 === 0) continue;
      const a = (v * 5 + 11) % 10007;
      sum = (sum + a) % 1000003;
      count++;
      wAcc = (wAcc + a * ((wIdx % 17) + 1)) % 1000003;
      wIdx++;
      if (empty) {
        empty = false;
        lo = a;
        hi = a;
      } else {
        if (a < lo) lo = a;
        if (a > hi) hi = a;
      }
    }
    const res = (sum + count * 17 + wAcc * 3 + (hi - lo)) % 1000003;
    acc = (acc + res) % 1000003;
  }
  return acc;
};
