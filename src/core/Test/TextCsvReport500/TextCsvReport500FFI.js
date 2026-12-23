// FP-style native JS implementation (persistent AVL ordered map); preparation is outside the timed action.

const ht = (t) => (t === null ? 0 : t.h);

const mk = (k, v, l, r) => {
  const hl = ht(l);
  const hr = ht(r);
  return { k, v, l, r, h: 1 + (hl > hr ? hl : hr) };
};

const rotR = (n) => {
  const l = n.l;
  return mk(l.k, l.v, l.l, mk(n.k, n.v, l.r, n.r));
};

const rotL = (n) => {
  const r = n.r;
  return mk(r.k, r.v, mk(n.k, n.v, n.l, r.l), r.r);
};

const bal = (k, v, l, r) => {
  const d = ht(l) - ht(r);
  if (d > 1) {
    if (ht(l.l) >= ht(l.r)) {
      return rotR(mk(k, v, l, r));
    }
    return rotR(mk(k, v, rotL(l), r));
  }
  if (d < -1) {
    if (ht(r.r) >= ht(r.l)) {
      return rotL(mk(k, v, l, r));
    }
    return rotL(mk(k, v, l, rotR(r)));
  }
  return mk(k, v, l, r);
};

const ins = (t, k, v) => {
  if (t === null) return mk(k, v, null, null);
  if (k < t.k) return bal(t.k, t.v, ins(t.l, k, v), t.r);
  if (k > t.k) return bal(t.k, t.v, t.l, ins(t.r, k, v));
  return mk(k, v, t.l, t.r);
};

const lookup = (t, k) => {
  let c = t;
  while (c !== null) {
    if (k < c.k) c = c.l;
    else if (k > c.k) c = c.r;
    else return c.v;
  }
  return null;
};

const foldInOrder = (t, acc) => {
  if (t === null) return acc;
  const a1 = foldInOrder(t.l, acc);
  const st = t.v;
  const a2 = (a1 * 31 + st.count * 7 + st.totalCents + st.maxCents) % 1000003;
  return foldInOrder(t.r, a2);
};

const parseCsvFields = (line) => {
  const acc = [];
  let cur = '';
  let inQ = false;
  const n = line.length;
  let i = 0;
  while (i < n) {
    const c = line[i];
    if (c === '"') {
      if (inQ && i + 1 < n && line[i + 1] === '"') {
        cur += '"';
        i += 2;
      } else {
        inQ = !inQ;
        i++;
      }
    } else if (c === ',' && !inQ) {
      acc.push(cur);
      cur = '';
      i++;
    } else {
      cur += c;
      i++;
    }
  }
  acc.push(cur);
  return acc;
};

const parseIntSimple = (s) => {
  const n = s.length;
  let acc = 0;
  for (let i = 0; i < n; i++) {
    const d = s.charCodeAt(i) - 48;
    if (d >= 0 && d <= 9) {
      acc = acc * 10 + d;
    } else {
      break;
    }
  }
  return acc;
};

export const makeAction = (size) => () => {
  const cats = ['books', 'food', 'tech', 'home', 'music', 'games', 'tools', 'sport'];
  const lines = Array.from({ length: size }, (_, i) => {
    const cat = cats[i % 8];
    const qty = 1 + ((i * 3) % 9);
    const price = 100 + ((i * 47 + 19) % 900);
    const note = i % 5 === 0 ? '"item, ' + i + '"' : 'item_' + i;
    return i + ',' + cat + ',' + qty + ',' + price + ',' + note;
  });
  const csv = lines.join('\n');

  return (_count) => {
    const rows = csv.split('\n');
    const agg = rows.reduce((m, line) => {
      const cols = parseCsvFields(line);
      const cat = cols[1] ?? '';
      if (cat === '') return m;
      const qty = parseIntSimple(cols[2] ?? '0');
      const price = parseIntSimple(cols[3] ?? '0');
      const amt = qty * price;
      const st = lookup(m, cat);
      if (st === null) {
        return ins(m, cat, { count: 1, totalCents: amt, maxCents: amt });
      }
      return ins(m, cat, {
        count: st.count + 1,
        totalCents: st.totalCents + amt,
        maxCents: amt > st.maxCents ? amt : st.maxCents,
      });
    }, null);
    return foldInOrder(agg, 0);
  };
};
