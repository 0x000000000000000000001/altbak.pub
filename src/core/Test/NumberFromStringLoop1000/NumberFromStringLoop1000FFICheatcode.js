// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const samples = new Array(size);
  for (let i = 0; i < size; i++) {
    const r = i & 3;
    if (r === 0) samples[i] = (i % 97) + ".25";
    else if (r === 1) samples[i] = "-" + ((i % 53) + 1) + ".5";
    else if (r === 2) samples[i] = ((i % 9) + 1) + ".5e2";
    else samples[i] = "badnum" + i;
  }
  return count => {
    let total = 0.0;
    for (let i = 0; i < count; i++) {
      const v = Number(samples[i]);
      total += Number.isFinite(v) ? v : -1.0;
    }
    return Math.floor(total * 100.0);
  };
};
