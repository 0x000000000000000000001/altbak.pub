// FP-style native JS implementation; preparation is outside the timed action.

const findChar = (s, ch, i, n) => {
  while (i < n) {
    if (s[i] === ch) return i;
    i++;
  }
  return n;
};

const parseInlines = (s) => {
  const n = s.length;
  const acc = [];
  let buf = '';
  let i = 0;
  while (i < n) {
    const c = s[i];
    if (c === '`') {
      const end = findChar(s, '`', i + 1, n);
      if (buf !== '') {
        acc.push({ tag: 0, s: buf });
        buf = '';
      }
      acc.push({ tag: 1, s: s.slice(i + 1, end) });
      i = end + 1;
    } else if (c === '*' && i + 1 < n && s[i + 1] === '*') {
      const end = findChar(s, '*', i + 2, n);
      if (buf !== '') {
        acc.push({ tag: 0, s: buf });
        buf = '';
      }
      acc.push({ tag: 2, s: s.slice(i + 2, end) });
      i = end + 2;
    } else {
      buf += c;
      i++;
    }
  }
  if (buf !== '') {
    acc.push({ tag: 0, s: buf });
  }
  return acc;
};

const parseLine = (line) => {
  const len = line.length;
  if (len >= 3 && line.startsWith('###')) {
    return { tag: 0, lvl: 3, xs: parseInlines(len > 4 ? line.slice(4) : '') };
  }
  if (len >= 2 && line.startsWith('##')) {
    return { tag: 0, lvl: 2, xs: parseInlines(len > 3 ? line.slice(3) : '') };
  }
  if (len >= 1 && line[0] === '#') {
    return { tag: 0, lvl: 1, xs: parseInlines(len > 2 ? line.slice(2) : '') };
  }
  if (len >= 2 && line.startsWith('- ')) {
    return { tag: 1, xs: parseInlines(line.slice(2)) };
  }
  return { tag: 2, xs: parseInlines(line) };
};

const renderInline = (inNode) => {
  if (inNode.tag === 0) return inNode.s;
  if (inNode.tag === 1) return '<code>' + inNode.s + '</code>';
  return '<strong>' + inNode.s + '</strong>';
};

const renderBlock = (b) => {
  const inner = b.xs.map(renderInline).join('');
  if (b.tag === 0) {
    const tag = 'h' + b.lvl;
    return '<' + tag + '>' + inner + '</' + tag + '>';
  }
  if (b.tag === 1) {
    return '<li>' + inner + '</li>';
  }
  return '<p>' + inner + '</p>';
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
  const lines = Array.from({ length: size }, (_, i) => {
    const m = i % 5;
    if (m === 0) return '# Section ' + i + ' with `code_' + i + '`';
    if (m === 1) return '## Sub **bold' + i + '** item';
    if (m === 2) return '- bullet `k' + i + '` and **val' + i + '**';
    if (m === 3) return '### Note ' + i;
    return 'Plain text line ' + i + ' with `inline` and **emphasis** end.';
  });
  const doc = lines.join('\n');

  return (_count) => {
    const html = doc
      .split('\n')
      .map((line) => renderBlock(parseLine(line)))
      .join('\n');
    return (html.length * 13 + hashStr(html)) % 1000003;
  };
};
