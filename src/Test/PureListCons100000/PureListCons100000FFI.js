// FP-style native implementation; preparation is outside the timed action.
const buildList = count => {
  let acc = null;
  for (let n = count; n > 0; n--) acc = { head: (n % 1000) + 1, tail: acc };
  return acc;
};
const foldList = (f, init, list) => {
  let acc = init;
  let cur = list;
  let idx = 0;
  while (cur !== null) {
    acc = f(idx)(acc)(cur.head);
    cur = cur.tail;
    idx++;
  }
  return acc;
};
export const makeAction = _size => () => count => {
  const list = buildList(count);
  return foldList(idx => total => x => total + (1 + (idx % 2)) * x, 0, list);
};
