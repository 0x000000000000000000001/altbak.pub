// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const inputs = new Array(size);
  for (let i = 0; i < size; i++) inputs[i] = `user_${i} sent msg_${(i * 17) % 99} with code_${(i * 31) % 500}`;
  const rx = /([a-z]+)_([0-9]+)/g;
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      const out = inputs[i].replace(rx, "[$1:$2]");
      acc = (acc + out.length) % 1000003;
    }
    return acc;
  };
};
