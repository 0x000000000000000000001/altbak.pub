// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const n0 = size > 0 ? size | 0 : 0;
  const totalEvents = n0 * 2;
  const ex = new Int32Array(totalEvents);
  const ey1 = new Int32Array(totalEvents);
  const ey2 = new Int32Array(totalEvents);
  const ed = new Int8Array(totalEvents);
  let k = 0;
  for (let i = 0; i < n0; i++) {
    const x1 = (i * 37 + 11) % 420;
    const y1 = (i * 53 + 7) % 420;
    const w = 10 + ((i * 19 + 3) % 70);
    const h = 10 + ((i * 23 + 5) % 70);
    const y2 = y1 + h;

    ex[k] = x1;
    ey1[k] = y1;
    ey2[k] = y2;
    ed[k] = 1;
    k++;

    ex[k] = x1 + w;
    ey1[k] = y1;
    ey2[k] = y2;
    ed[k] = -1;
    k++;
  }

  return (count) => {
    let m = count <= 0 ? 0 : (count | 0) * 2;
    if (m > totalEvents) m = totalEvents;
    const usePacked = m <= 0x100000;
    let order;
    if (usePacked) {
      order = new Int32Array(m);
      for (let i = 0; i < m; i++) {
        order[i] = (ex[i] << 20) | i;
      }
      order.sort();
    } else {
      order = new Float64Array(m);
      for (let i = 0; i < m; i++) {
        order[i] = ex[i] * 4294967296 + i;
      }
      order.sort();
    }

    const cover = new Int32Array(500);
    let prevX = 0;
    let active = 0;
    let area = 0;
    for (let i = 0; i < m; i++) {
      const idx = usePacked ? (order[i] & 0xFFFFF) : (order[i] % 4294967296);
      const x = ex[idx];
      area = (area + (x - prevX) * active) % 1000003;
      const d = ed[idx];
      const yEnd = ey2[idx];
      for (let y = ey1[idx]; y < yEnd; y++) {
        const c = cover[y];
        const c2 = c + d;
        cover[y] = c2;
        if (c === 0 && c2 > 0) {
          active++;
        } else if (c > 0 && c2 === 0) {
          active--;
        }
      }
      prevX = x;
    }
    return area | 0;
  };
};
