// Imperative native JS implementation; preparation is outside the timed action.

const escapeInner = (s) => {
  const n = s.length;
  let start = 0;
  let out = '';
  for (let i = 0; i < n; i++) {
    const c = s.charCodeAt(i);
    if (c === 34) {
      out += s.slice(start, i) + '\\"';
      start = i + 1;
    } else if (c === 92) {
      out += s.slice(start, i) + '\\\\';
      start = i + 1;
    } else if (c === 10) {
      out += s.slice(start, i) + '\\n';
      start = i + 1;
    }
  }
  if (start === 0) return s;
  return out + s.slice(start);
};

export const makeAction = (size) => () => {
  const names = new Array(size);
  for (let i = 0; i < size; i++) {
    names[i] = i % 7 === 0 ? 'item_' + i + '\\"ok' : 'item_' + i;
  }

  return (count) => {
    let out = '[';
    for (let i = 0; i < count; i++) {
      if (i > 0) out += ',';
      out +=
        '{"id":' +
        i +
        ',"name":"' +
        escapeInner(names[i]) +
        '","active":' +
        ((i & 1) === 0 ? 'true' : 'false') +
        ',"tags":[' +
        (i % 5) +
        ',' +
        ((i * 3) % 11) +
        ',' +
        ((i & 3) === 0 ? 'null' : '"std"') +
        ']}';
    }
    out += ']';
    const len = out.length;
    let h = 0;
    for (let i = 0; i < len; i++) {
      h = (h * 31 + out.charCodeAt(i)) % 1000003;
    }
    return (len * 17 + h) % 1000003;
  };
};
