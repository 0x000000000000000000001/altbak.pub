// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => (i * 23 + 7) % 997);
  return count => {
    const ref = { v: 0 };
    for (let i = 0; i < count; i++) ref.v = (ref.v + i * 3) % 1000003;
    xs.forEach(x => { ref.v = (ref.v + x) % 1000003; });
    let eRes = 0;
    for (const x of xs) {
      if (x < 0) { eRes = -1; break; }
      eRes = (eRes + x * 5) % 1000003;
    }
    const effRes = xs.reduce((acc, x) => (acc + x + (ref.v % 17)) % 1000003, 0);
    return (eRes + effRes + ref.v) % 1000003;
  };
};
