// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const input = Array.from({ length: size }, (_, i) => i + 1);
  return count => {
    let a = 0;
    for (let i = 0; i < count; i++) {
      if (input[i] === 9999) { a = input[i]; break; }
    }
    let b = -1;
    for (let i = 0; i < count; i++) {
      if (input[i] === -1) { b = input[i]; break; }
    }
    return a + b;
  };
};
