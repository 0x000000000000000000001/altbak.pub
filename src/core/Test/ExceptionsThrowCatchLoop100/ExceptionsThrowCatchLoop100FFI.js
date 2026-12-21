// FP-style native implementation; preparation is outside the timed action.
const catchEffect = (handler, action) => {
  try { return action(); }
  catch (e) { return handler(e); }
};
export const makeAction = _size => () => count => {
  let acc = 0;
  for (let i = 1; i <= count; i++) {
    const len = catchEffect(e => e.message.length, () => { throw new Error("boom"); });
    acc += i + len;
  }
  return acc;
};
