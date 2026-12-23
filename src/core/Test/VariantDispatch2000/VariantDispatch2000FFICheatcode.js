// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => {
  const tblTag = new Int32Array([0, 1, 3, 4, 5, 2, 5, 0]);
  const tblA = new Int32Array([17, 3, 11, 23, 13, 50, 0, 31]);
  const tblB = new Int32Array([3, 19, 0, 29, 0, 400000, 0, 2]);
  const tblP = new Uint8Array([0, 0, 0, 0, 1, 0, 0, 0]);

  return (n) => {
    let total = 42;
    let energy = 7;
    let count = 0;
    let acc = 0;

    for (let i = 0; i < n; i++) {
      const m = i % 6;
      let s1;
      if (m === 0) {
        const a1 = ((i * 7 + total) % 97) + 1;
        const b1 = (i % 5) + 1;
        total = (total + a1 * b1) % 1000003;
        count++;
        s1 = (a1 + b1 * 3) % 997;
      } else if (m === 1) {
        const a1 = (i % 7) + 2;
        const b1 = (i * 3 + 11) % 89;
        total = (total * a1 + b1) % 1000003;
        energy = (energy + b1) % 1009;
        s1 = (a1 * 13 + b1) % 997;
      } else if (m === 2) {
        if (total < 100) total = 100;
        else if (total > 500000) total = 500000;
        count++;
        s1 = (500000 - 100 + 7) % 997;
      } else if (m === 3) {
        const a1 = (i * 11 + 3) % 43;
        total = (total + a1 * 7 + energy) % 1000003;
        energy = (energy + a1) % 1009;
        s1 = (a1 * 19 + 5) % 997;
      } else if (m === 4) {
        const a1 = (i * 5 + 2) % 61;
        const b1 = (total + i) % 59;
        total = (total + a1 * 3 + b1 * 5) % 1000003;
        energy = (energy + a1 + b1) % 1009;
        count++;
        s1 = (a1 * 7 + b1 * 11) % 997;
      } else {
        if (i % 12 === 5) {
          count++;
          s1 = 13;
        } else {
          const a1 = (i * 3 + 7) % 37;
          total = (total + a1 * 11) % 1000003;
          energy = (energy + a1) % 1009;
          s1 = (a1 * 23 + 1) % 997;
        }
      }

      const idx = i & 7;
      const t2 = tblTag[idx];
      const a2 = tblA[idx];
      const b2 = tblB[idx];
      let s2;
      if (t2 === 0) {
        total = (total + a2 * b2) % 1000003;
        count++;
        s2 = (a2 + b2 * 3) % 997;
      } else if (t2 === 1) {
        total = (total * a2 + b2) % 1000003;
        energy = (energy + b2) % 1009;
        s2 = (a2 * 13 + b2) % 997;
      } else if (t2 === 2) {
        if (total < a2) total = a2;
        else if (total > b2) total = b2;
        count++;
        s2 = (b2 - a2 + 7) % 997;
      } else if (t2 === 3) {
        total = (total + a2 * 7 + energy) % 1000003;
        energy = (energy + a2) % 1009;
        s2 = (a2 * 19 + 5) % 997;
      } else if (t2 === 4) {
        total = (total + a2 * 3 + b2 * 5) % 1000003;
        energy = (energy + a2 + b2) % 1009;
        count++;
        s2 = (a2 * 7 + b2 * 11) % 997;
      } else {
        if (tblP[idx] !== 0) {
          total = (total + a2 * 11) % 1000003;
          energy = (energy + a2) % 1009;
          s2 = (a2 * 23 + 1) % 997;
        } else {
          count++;
          s2 = 13;
        }
      }

      acc = (acc + s1 + s2 * 3) % 1000003;
    }
    return (acc + total + energy * 3 + count * 7) % 1000003;
  };
};
