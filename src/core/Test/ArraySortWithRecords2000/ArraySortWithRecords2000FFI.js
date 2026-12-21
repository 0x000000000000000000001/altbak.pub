// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const items = Array.from({ length: size }, (_, i) => ({ id: i, score: (i * 97 + 31) % 503, tag: "item_" + (i % 17) }));
  return _count => items.slice().sort((a, b) => a.score - b.score)
    .reduce((acc, r, i) => (acc + (i + 1) * (r.score + 1) + r.id) % 1000003, 0);
};
