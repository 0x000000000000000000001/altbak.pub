// FP-style native implementation; preparation is outside the timed action.
const tryEffect = fn => {
  try { return { ok: true, value: fn() }; }
  catch (e) { return { ok: false, error: e }; }
};
export const makeAction = _size => () => count => {
  let acc = 0;
  for (let i = 1; i <= count; i++) {
    const res = tryEffect(() => acc + i);
    if (res.ok) acc = res.value;
  }
  return acc;
};
