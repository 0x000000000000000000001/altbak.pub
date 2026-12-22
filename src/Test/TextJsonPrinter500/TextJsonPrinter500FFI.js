// FP-style native JS implementation; preparation is outside the timed action.

const escapeStr = (s) => {
  const n = s.length;
  let out = '"';
  for (let i = 0; i < n; i++) {
    const c = s[i];
    if (c === '"') {
      out += '\\"';
    } else if (c === '\\') {
      out += '\\\\';
    } else if (c === '\n') {
      out += '\\n';
    } else {
      out += c;
    }
  }
  return out + '"';
};

const printJson = (j) => {
  const tag = j.tag;
  if (tag === 0) return 'null';
  if (tag === 1) return j.b ? 'true' : 'false';
  if (tag === 2) return String(j.n);
  if (tag === 3) return escapeStr(j.s);
  if (tag === 4) return '[' + j.xs.map(printJson).join(',') + ']';
  return '{' + j.kvs.map(([k, v]) => escapeStr(k) + ':' + printJson(v)).join(',') + '}';
};

const mkItem = (i) => {
  const name = 'item_' + i + (i % 7 === 0 ? '\\"ok' : '');
  const third = i % 4 === 0 ? { tag: 0 } : { tag: 3, s: 'std' };
  return {
    tag: 5,
    kvs: [
      ['id', { tag: 2, n: i }],
      ['name', { tag: 3, s: name }],
      ['active', { tag: 1, b: i % 2 === 0 }],
      [
        'tags',
        {
          tag: 4,
          xs: [
            { tag: 2, n: i % 5 },
            { tag: 2, n: (i * 3) % 11 },
            third,
          ],
        },
      ],
    ],
  };
};

const hashStr = (s) => {
  const n = s.length;
  let acc = 0;
  for (let i = 0; i < n; i++) {
    acc = (acc * 31 + s.charCodeAt(i)) % 1000003;
  }
  return acc;
};

export const makeAction = (size) => () => {
  const items = Array.from({ length: size }, (_, i) => mkItem(i));
  const doc = { tag: 4, xs: items };

  return (count) => {
    const d = count === items.length ? doc : { tag: 4, xs: items.slice(0, count) };
    const out = printJson(d);
    return (out.length * 17 + hashStr(out)) % 1000003;
  };
};
