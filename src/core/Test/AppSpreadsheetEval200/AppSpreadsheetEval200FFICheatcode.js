// Imperative native JS implementation; preparation is outside the timed action.

const evalCell = (idx, vals, done) => {
  if (done[idx] !== 0) return vals[idx];
  let v;
  if (idx < 20) {
    v = 3 + ((idx * 11 + 5) % 47);
  } else {
    const m = idx % 5;
    if (m === 0) {
      const a = evalCell(idx - 1, vals, done);
      const b = (evalCell(idx - 7, vals, done) * 3) % 1000003;
      v = (a + b) % 1000003;
    } else if (m === 1) {
      const lo = idx > 8 ? idx - 8 : 0;
      let s = 0;
      for (let k = lo; k < idx; k++) {
        s = (s + evalCell(k, vals, done)) % 1000003;
      }
      v = s;
    } else if (m === 2) {
      const c = evalCell(idx - 3, vals, done);
      if ((c & 1) === 0) {
        v = (evalCell(idx - 2, vals, done) + 11) % 1000003;
      } else {
        v = (evalCell(idx - 5, vals, done) * 2) % 1000003;
      }
    } else if (m === 3) {
      const a = evalCell((idx * 3) % idx, vals, done);
      const b = (evalCell(idx - 1, vals, done) + 1) % 1000003;
      v = (a * b) % 1000003;
    } else {
      const lo = idx > 5 ? idx - 5 : 0;
      let s = 0;
      for (let k = lo; k < idx; k++) {
        s = (s + evalCell(k, vals, done)) % 1000003;
      }
      v = (s + evalCell(idx - 9, vals, done)) % 1000003;
    }
  }
  vals[idx] = v;
  done[idx] = 1;
  return v;
};

export const makeAction = (_size) => () => (count) => {
  const vals = new Int32Array(count);
  const done = new Uint8Array(count);
  let acc = 0;
  for (let i = 0; i < count; i++) {
    acc = (acc * 7 + evalCell(i, vals, done)) % 1000003;
  }
  return acc;
};
