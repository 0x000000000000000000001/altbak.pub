// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const cats = ['books', 'food', 'tech', 'home', 'music', 'games', 'tools', 'sport'];
  const lines = new Array(size);
  for (let i = 0; i < size; i++) {
    const qty = 1 + ((i * 3) % 9);
    const price = 100 + ((i * 47 + 19) % 900);
    const note = i % 5 === 0 ? '"item, ' + i + '"' : 'item_' + i;
    lines[i] = i + ',' + cats[i % 8] + ',' + qty + ',' + price + ',' + note;
  }
  const csv = lines.join('\n');

  return (_count) => {
    const stats = new Map();
    let p = 0;
    const slen = csv.length;
    while (p < slen) {
      let nl = csv.indexOf('\n', p);
      if (nl < 0) nl = slen;

      const c0 = csv.indexOf(',', p);
      if (c0 < 0 || c0 > nl) {
        p = nl + 1;
        continue;
      }
      p = c0 + 1;

      let c1 = csv.indexOf(',', p);
      if (c1 < 0 || c1 > nl) c1 = nl;
      const cat = csv.slice(p, c1);
      p = c1 < nl ? c1 + 1 : nl;

      let qty = 0;
      while (p < nl) {
        const d = csv.charCodeAt(p) - 48;
        if (d < 0 || d > 9) break;
        qty = qty * 10 + d;
        p++;
      }
      while (p < nl && csv.charCodeAt(p) !== 44) p++;
      if (p < nl) p++;

      let price = 0;
      while (p < nl) {
        const d = csv.charCodeAt(p) - 48;
        if (d < 0 || d > 9) break;
        price = price * 10 + d;
        p++;
      }
      p = nl + 1;

      if (cat === '') continue;
      const amt = qty * price;
      const st = stats.get(cat);
      if (st !== undefined) {
        st[0]++;
        st[1] += amt;
        if (amt > st[2]) st[2] = amt;
      } else {
        stats.set(cat, [1, amt, amt]);
      }
    }

    const keys = Array.from(stats.keys()).sort();
    let acc = 0;
    for (let i = 0; i < keys.length; i++) {
      const st = stats.get(keys[i]);
      acc = (acc * 31 + st[0] * 7 + st[1] + st[2]) % 1000003;
    }
    return acc;
  };
};
