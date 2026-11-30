// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = new Int32Array(size);
  for (let i = 0; i < size; i++) xs[i] = (i * 41 + 7) % 5000;
  return count => {
    let s1 = 0, yesIdx = 0, s2 = 0, spanOpen = true, restLen = 0;
    for (let i = 0; i < count; i++) {
      const x = xs[i];
      if (x % 3 === 0) {
        s1 = (s1 + ((x + yesIdx * 2) % 1000003)) % 1000003;
        yesIdx++;
      } else if (spanOpen && x < 4500) {
        s2 = (s2 + x) % 1000003;
      } else {
        spanOpen = false;
        restLen++;
      }
    }
    return (s1 + s2 + restLen) % 1000003;
  };
};
