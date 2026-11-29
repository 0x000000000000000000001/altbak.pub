// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => count => {
  let acc = 0;
  for (let i = 1; i <= count; i++) {
    try {
      throw new Error("boom");
    } catch (e) {
      acc += i + e.message.length;
    }
  }
  return acc;
};
