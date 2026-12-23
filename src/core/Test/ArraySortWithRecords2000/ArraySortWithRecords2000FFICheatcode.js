// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const items = new Array(size);
  for (let i = 0; i < size; i++) items[i] = { id: i, score: (i * 97 + 31) % 503, tag: "item_" + (i % 17) };
  return count => {
    const out = items.slice(0, count);
    out.sort((a, b) => a.score - b.score);
    let acc = 0;
    for (let i = 0; i < count; i++) acc = (acc + (i + 1) * (out[i].score + 1) + out[i].id) % 1000003;
    return acc;
  };
};
