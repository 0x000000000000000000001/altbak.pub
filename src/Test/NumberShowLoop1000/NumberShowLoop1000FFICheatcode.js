// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const nums = new Float64Array(size);
  for (let i = 0; i < size; i++) {
    const r = i & 3;
    if (r === 0) nums[i] = (i % 97) + 0.25;
    else if (r === 1) nums[i] = -((i % 53) + 1 + 0.5);
    else if (r === 2) nums[i] = (i % 89) + 1;
    else nums[i] = (i % 41) + 0.75;
  }
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      let s = String(nums[i]);
      if (s.indexOf(".") === -1 && s.indexOf("e") === -1) s += ".0";
      acc += s.length;
    }
    return acc;
  };
};
