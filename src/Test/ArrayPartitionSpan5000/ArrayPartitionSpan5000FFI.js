// FP-style native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => (i * 41 + 7) % 5000);
  return _count => {
    const yes = [], no = [];
    for (const x of xs) (x % 3 === 0 ? yes : no).push(x);
    const indexed = yes.map((x, i) => (x + i * 2) % 1000003);
    let split = 0;
    while (split < no.length && no[split] < 4500) split++;
    const rev = no.slice(0, split).reverse();
    const s1 = indexed.reduce((a, b) => (a + b) % 1000003, 0);
    const s2 = rev.reduce((a, b) => (a + b) % 1000003, 0);
    return (s1 + s2 + (no.length - split)) % 1000003;
  };
};
