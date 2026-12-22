// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const lines = new Array(size);
  for (let i = 0; i < size; i++) {
    const m = i % 5;
    if (m === 0) lines[i] = '# Section ' + i + ' with `code_' + i + '`';
    else if (m === 1) lines[i] = '## Sub **bold' + i + '** item';
    else if (m === 2) lines[i] = '- bullet `k' + i + '` and **val' + i + '**';
    else if (m === 3) lines[i] = '### Note ' + i;
    else lines[i] = 'Plain text line ' + i + ' with `inline` and **emphasis** end.';
  }
  const doc = lines.join('\n');

  return (_count) => {
    let out = '';
    let p = 0;
    const dlen = doc.length;
    let first = true;
    while (p < dlen) {
      let nl = doc.indexOf('\n', p);
      if (nl < 0) nl = dlen;
      if (!first) out += '\n';
      first = false;
      const llen = nl - p;
      let close = '</p>';
      let start = p;
      if (llen >= 3 && doc.charCodeAt(p) === 35 && doc.charCodeAt(p + 1) === 35 && doc.charCodeAt(p + 2) === 35) {
        out += '<h3>';
        close = '</h3>';
        start = p + 4;
      } else if (llen >= 2 && doc.charCodeAt(p) === 35 && doc.charCodeAt(p + 1) === 35) {
        out += '<h2>';
        close = '</h2>';
        start = p + 3;
      } else if (llen >= 1 && doc.charCodeAt(p) === 35) {
        out += '<h1>';
        close = '</h1>';
        start = p + 2;
      } else if (llen >= 2 && doc.charCodeAt(p) === 45 && doc.charCodeAt(p + 1) === 32) {
        out += '<li>';
        close = '</li>';
        start = p + 2;
      } else {
        out += '<p>';
      }

      let i = start;
      let litStart = start;
      while (i < nl) {
        const c = doc.charCodeAt(i);
        if (c === 96) {
          if (i > litStart) out += doc.slice(litStart, i);
          let e = doc.indexOf('`', i + 1);
          if (e < 0 || e > nl) e = nl;
          out += '<code>' + doc.slice(i + 1, e) + '</code>';
          i = e + 1;
          litStart = i;
        } else if (c === 42 && i + 1 < nl && doc.charCodeAt(i + 1) === 42) {
          if (i > litStart) out += doc.slice(litStart, i);
          let e = doc.indexOf('*', i + 2);
          if (e < 0 || e > nl) e = nl;
          out += '<strong>' + doc.slice(i + 2, e) + '</strong>';
          i = e + 2;
          litStart = i;
        } else {
          i++;
        }
      }
      if (litStart < nl) out += doc.slice(litStart, nl);
      out += close;
      p = nl + 1;
    }

    const olen = out.length;
    let h = 0;
    for (let i = 0; i < olen; i++) {
      h = (h * 31 + out.charCodeAt(i)) % 1000003;
    }
    return (olen * 13 + h) % 1000003;
  };
};
