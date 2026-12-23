// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };
  const runST = (f) => f();
  const peekOr = (idx, arr) => (idx >= 0 && idx < arr.length ? arr[idx] : 0);
  const poke = (idx, val, arr) => {
    if (idx >= 0 && idx < arr.length) arr[idx] = val;
  };
  const absInt = (v) => (v < 0 ? -v : v);

  const blurCols = (x, xEnd, r0, r1, r2, src, dst) => {
    if (x >= xEnd) return;
    const p00 = peekOr(r0 + x - 1, src);
    const p01 = peekOr(r0 + x, src);
    const p02 = peekOr(r0 + x + 1, src);
    const p10 = peekOr(r1 + x - 1, src);
    const p11 = peekOr(r1 + x, src);
    const p12 = peekOr(r1 + x + 1, src);
    const p20 = peekOr(r2 + x - 1, src);
    const p21 = peekOr(r2 + x, src);
    const p22 = peekOr(r2 + x + 1, src);
    const v = (p00 + p01 * 2 + p02 + p10 * 2 + p11 * 4 + p12 * 2 + p20 + p21 * 2 + p22) >> 4;
    poke(r1 + x, v, dst);
    blurCols(x + 1, xEnd, r0, r1, r2, src, dst);
  };

  const blurRows = (y, yEnd, sz, src, dst) => {
    if (y >= yEnd) return;
    blurCols(1, sz - 1, (y - 1) * sz, y * sz, (y + 1) * sz, src, dst);
    blurRows(y + 1, yEnd, sz, src, dst);
  };

  const sobelCols = (x, xEnd, r0, r1, r2, acc, imgA) => {
    if (x >= xEnd) return acc;
    const p00 = peekOr(r0 + x - 1, imgA);
    const p01 = peekOr(r0 + x, imgA);
    const p02 = peekOr(r0 + x + 1, imgA);
    const p10 = peekOr(r1 + x - 1, imgA);
    const p12 = peekOr(r1 + x + 1, imgA);
    const p20 = peekOr(r2 + x - 1, imgA);
    const p21 = peekOr(r2 + x, imgA);
    const p22 = peekOr(r2 + x + 1, imgA);
    const gx = (p02 + p12 * 2 + p22) - (p00 + p10 * 2 + p20);
    const gy = (p20 + p21 * 2 + p22) - (p00 + p01 * 2 + p02);
    const mag = absInt(gx) + absInt(gy);
    return sobelCols(x + 1, xEnd, r0, r1, r2, mod(acc * 3 + mag, 1000003), imgA);
  };

  const sobelRows = (y, yEnd, sz, acc, imgA) => {
    if (y >= yEnd) return acc;
    const acc2 = sobelCols(1, sz - 1, (y - 1) * sz, y * sz, (y + 1) * sz, acc, imgA);
    return sobelRows(y + 1, yEnd, sz, acc2, imgA);
  };

  const filterImage = (sz, img) =>
    runST(() => {
      const blur = new Array(sz * sz).fill(0);
      blurRows(1, sz - 1, sz, img, blur);
      return sobelRows(1, sz - 1, sz, 0, blur);
    });

  const total = size * size;
  const img = [];
  for (let i = 0; i < total; i++) {
    img.push(mod(i * 53 + 17, 256));
  }

  return (count) => {
    const ct = count * count;
    const slice = ct === img.length ? img : img.slice(0, ct);
    return filterImage(count, slice) | 0;
  };
};
