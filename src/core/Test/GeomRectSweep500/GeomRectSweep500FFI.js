// FP-style native JS implementation (merge sort and persistent segment tree); preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mergeSort = (xs) => {
    const len = xs.length;
    if (len <= 1) return xs;
    const mid = len >> 1;
    const left = mergeSort(xs.slice(0, mid));
    const right = mergeSort(xs.slice(mid));
    const out = [];
    let i = 0;
    let j = 0;
    const nl = left.length;
    const nr = right.length;
    while (i < nl && j < nr) {
      if (left[i].x <= right[j].x) {
        out.push(left[i++]);
      } else {
        out.push(right[j++]);
      }
    }
    while (i < nl) out.push(left[i++]);
    while (j < nr) out.push(right[j++]);
    return out;
  };

  const segUpdate = (node, lo, hi, y1, y2, delta) => {
    if (y2 <= lo || hi <= y1) {
      return node;
    }
    let cnt = node === null ? 0 : node.cnt;
    let l = node === null ? null : node.l;
    let r = node === null ? null : node.r;
    if (y1 <= lo && hi <= y2) {
      cnt += delta;
    } else {
      const mid = (lo + hi) >> 1;
      l = segUpdate(l, lo, mid, y1, y2, delta);
      r = segUpdate(r, mid, hi, y1, y2, delta);
    }
    let len;
    if (cnt > 0) {
      len = hi - lo;
    } else if (hi - lo === 1) {
      len = 0;
    } else {
      len = (l === null ? 0 : l.len) + (r === null ? 0 : r.len);
    }
    if (cnt === 0 && len === 0 && l === null && r === null) {
      return null;
    }
    return { cnt, len, l, r };
  };

  const n0 = size > 0 ? size | 0 : 0;
  const events = [];
  for (let i = 0; i < n0; i++) {
    const x1 = (i * 37 + 11) % 420;
    const y1 = (i * 53 + 7) % 420;
    const w = 10 + ((i * 19 + 3) % 70);
    const h = 10 + ((i * 23 + 5) % 70);
    events.push({ x: x1, y1, y2: y1 + h, delta: 1 });
    events.push({ x: x1 + w, y1, y2: y1 + h, delta: -1 });
  }

  return (count) => {
    const total = events.length;
    let m = count <= 0 ? 0 : (count | 0) * 2;
    if (m > total) m = total;
    const slice = m === total ? events : events.slice(0, m);
    const sorted = mergeSort(slice);
    const st = sorted.reduce(
      (cur, ev) => {
        const active = cur.tree === null ? 0 : cur.tree.len;
        const dx = ev.x - cur.prevX;
        const area = (cur.area + dx * active) % 1000003;
        const tree = segUpdate(cur.tree, 0, 500, ev.y1, ev.y2, ev.delta);
        return { prevX: ev.x, area, tree };
      },
      { prevX: 0, area: 0, tree: null }
    );
    return st.area | 0;
  };
};
