// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const samples = new Array(size);
  for (let i = 0; i < size; i++) {
    const r = i & 3;
    if (r === 0) samples[i] = String(i * 13 + 7);
    else if (r === 1) samples[i] = String(-(i * 7 + 3));
    else if (r === 2) samples[i] = "notanint" + i;
    else samples[i] = String(i * 5 + 11);
  }
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      const s = samples[i];
      let j = 0, neg = false;
      if (s.charCodeAt(0) === 45) { neg = true; j = 1; }
      let ok = j < s.length, val = 0;
      for (; j < s.length; j++) {
        const d = s.charCodeAt(j) - 48;
        if (d < 0 || d > 9) { ok = false; break; }
        val = val * 10 + d;
      }
      acc += ok ? (neg ? -val : val) : -1;
    }
    return acc;
  };
};
