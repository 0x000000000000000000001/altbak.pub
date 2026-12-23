// FP-style native implementation; preparation is outside the timed action.
const rev = xs => { let r = null; while (xs !== null) { r = { h: xs.h, t: r }; xs = xs.t; } return r; };
export const makeAction = _size => () => count => {
  let xs = null;
  for (let k = count; k > 0; k--) xs = { h: k, t: xs };
  let ev = null;
  for (let p = xs; p !== null; p = p.t) if (p.h % 2 === 0) ev = { h: p.h, t: ev };
  ev = rev(ev);
  let mp = null;
  for (let p = ev; p !== null; p = p.t) mp = { h: (p.h * 3 + 1) % 1000003, t: mp };
  const fwd = rev(mp);
  let acc = 0;
  for (let a = fwd, b = mp; a !== null && b !== null; a = a.t, b = b.t) {
    acc = (acc + ((a.h + b.h) % 1000003)) % 1000003;
  }
  return acc;
};
