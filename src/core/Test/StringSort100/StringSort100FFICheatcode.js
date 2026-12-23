// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const words = Array.from({ length: size }, (_, i) => "word_" + ((i * 73 + 19) % 97) + "_" + i);
  return count => {
    const xs = words.slice(0, count);
    xs.sort();
    let acc = 0;
    for (let idx = 0; idx < xs.length; idx++) {
      const s = xs[idx];
      acc += (1 + (idx % 3)) * (s.length * 17 + s.charCodeAt(5));
    }
    return acc;
  };
};
