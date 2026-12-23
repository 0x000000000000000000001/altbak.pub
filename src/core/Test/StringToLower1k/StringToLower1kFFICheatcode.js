// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = "HelloWorld_PureScript2026 ".repeat(size);
  return _count => {
    const out = input.toLowerCase();
    let total = 0;
    for (let i = 0; i < out.length; i++) total += out.charCodeAt(i);
    return total;
  };
};
