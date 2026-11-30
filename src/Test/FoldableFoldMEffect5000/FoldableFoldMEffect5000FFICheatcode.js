// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = new Int32Array(size);
  for (let i = 0; i < size; i++) xs[i] = (i * 23 + 7) % 997;
  return count => {
    let ref = 0;
    for (let i = 0; i < count; i++) ref = (ref + i * 3) % 1000003;
    for (let i = 0; i < count; i++) ref = (ref + xs[i]) % 1000003;
    let eRes = 0;
    for (let i = 0; i < count; i++) {
      if (xs[i] < 0) { eRes = -1; break; }
      eRes = (eRes + xs[i] * 5) % 1000003;
    }
    let effRes = 0;
    const r17 = ref % 17;
    for (let i = 0; i < count; i++) effRes = (effRes + xs[i] + r17) % 1000003;
    return (eRes + effRes + ref) % 1000003;
  };
};
