// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = 'line"a\\b\tc\n123456789'.repeat(size);
  return _count => {
    const out = JSON.stringify(input);
    let total = 0;
    for (let i = 0; i < out.length; i++) total += out.charCodeAt(i);
    return total;
  };
};
