// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };
  const runST = (f) => f();
  const zeroPt = { x: 0.0, y: 0.0 };
  const atPt = (i, arr) => (i >= 0 && i < arr.length ? arr[i] : zeroPt);
  const peekNum = (i, arr) => (i >= 0 && i < arr.length ? arr[i] : 0.0);
  const pokeNum = (i, v, arr) => {
    if (i >= 0 && i < arr.length) arr[i] = v;
  };
  const peekInt = (i, arr) => (i >= 0 && i < arr.length ? arr[i] : 0);
  const pokeInt = (i, v, arr) => {
    if (i >= 0 && i < arr.length) arr[i] = v;
  };

  const resetAcc = (c, k, sx, sy, cnt) => {
    if (c >= k) return;
    pokeNum(c, 0.0, sx);
    pokeNum(c, 0.0, sy);
    pokeInt(c, 0, cnt);
    resetAcc(c + 1, k, sx, sy, cnt);
  };

  const findNearest = (c, k, px, py, bestC, bestD, cx, cy) => {
    if (c >= k) return bestC;
    const mx = peekNum(c, cx);
    const my = peekNum(c, cy);
    const dx = px - mx;
    const dy = py - my;
    const d = dx * dx + dy * dy;
    if (d < bestD) {
      return findNearest(c + 1, k, px, py, c, d, cx, cy);
    }
    return findNearest(c + 1, k, px, py, bestC, bestD, cx, cy);
  };

  const assignAll = (i, n, k, pts, cx, cy, sx, sy, cnt) => {
    if (i >= n) return;
    const p = atPt(i, pts);
    const best = findNearest(0, k, p.x, p.y, 0, 1.0e18, cx, cy);
    const oldX = peekNum(best, sx);
    const oldY = peekNum(best, sy);
    const oldC = peekInt(best, cnt);
    pokeNum(best, oldX + p.x, sx);
    pokeNum(best, oldY + p.y, sy);
    pokeInt(best, oldC + 1, cnt);
    assignAll(i + 1, n, k, pts, cx, cy, sx, sy, cnt);
  };

  const updateCentroids = (c, k, cx, cy, sx, sy, cnt) => {
    if (c >= k) return;
    const count = peekInt(c, cnt);
    if (count > 0) {
      const ax = peekNum(c, sx);
      const ay = peekNum(c, sy);
      const inv = 1.0 / count;
      pokeNum(c, ax * inv, cx);
      pokeNum(c, ay * inv, cy);
    }
    updateCentroids(c + 1, k, cx, cy, sx, sy, cnt);
  };

  const iterLoop = (it, maxIt, n, k, pts, cx, cy, sx, sy, cnt) => {
    if (it >= maxIt) return;
    resetAcc(0, k, sx, sy, cnt);
    assignAll(0, n, k, pts, cx, cy, sx, sy, cnt);
    updateCentroids(0, k, cx, cy, sx, sy, cnt);
    iterLoop(it + 1, maxIt, n, k, pts, cx, cy, sx, sy, cnt);
  };

  const sumCentroids = (c, k, acc, cx, cy) => {
    if (c >= k) return acc;
    const mx = peekNum(c, cx);
    const my = peekNum(c, cy);
    return sumCentroids(c + 1, k, (acc + mx * (c + 1)) + my * 2.0, cx, cy);
  };

  const kmeans = (k, iters, pts) =>
    runST(() => {
      const n = pts.length;
      const cx = new Array(k);
      const cy = new Array(k);
      for (let i = 0; i < k; i++) {
        const p = atPt(i * 19, pts);
        cx[i] = p.x;
        cy[i] = p.y;
      }
      const sx = new Array(k).fill(0.0);
      const sy = new Array(k).fill(0.0);
      const cnt = new Array(k).fill(0);
      iterLoop(0, iters, n, k, pts, cx, cy, sx, sy, cnt);
      return sumCentroids(0, k, 0.0, cx, cy);
    });

  const pts0 = [];
  for (let i = 0; i < size; i++) {
    const cluster = mod(i, 8);
    const bx = mod(cluster, 4) * 10.0;
    const by = ((cluster / 4) | 0) * 10.0;
    const jx = (mod(i * 37 + 11, 29) - 14) * 0.25;
    const jy = (mod(i * 53 + 7, 29) - 14) * 0.25;
    pts0.push({ x: bx + jx, y: by + jy });
  }

  return (count) => {
    const slice = count === pts0.length ? pts0 : pts0.slice(0, count);
    const s = kmeans(8, 15, slice);
    return mod(Math.floor(s * 100.0) + 1000003, 1000003) | 0;
  };
};
