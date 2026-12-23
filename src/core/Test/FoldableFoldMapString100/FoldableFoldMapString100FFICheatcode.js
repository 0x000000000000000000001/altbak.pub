// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    let out = "";
    for (let i = 0; i < count; i++) out += input[i] + ",";
    let total = 0;
    for (let i = 0; i < out.length; i++) total += out.charCodeAt(i);
    return total;
  };
};
