// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = "abc_foo_12".repeat(size);
  return _count => {
    const out = input.replaceAll("foo", "barbaz");
    let total = 0;
    for (let i = 0; i < out.length; i++) total += out.charCodeAt(i);
    return total;
  };
};
