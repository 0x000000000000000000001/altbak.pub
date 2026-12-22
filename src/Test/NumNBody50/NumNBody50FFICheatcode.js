// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => {
  const initX = new Float64Array(24);
  const initY = new Float64Array(24);
  const initZ = new Float64Array(24);
  const initVx = new Float64Array(24);
  const initVy = new Float64Array(24);
  const initVz = new Float64Array(24);
  const mass = new Float64Array(24);
  for (let i = 0; i < 24; i++) {
    const fi = i + 1;
    initX[i] = Math.sin(fi * 0.7) * 2.5;
    initY[i] = Math.cos(fi * 1.1) * 2.5;
    initZ[i] = Math.sin(fi * 1.7) * 1.2;
    initVx[i] = Math.cos(fi * 0.5) * 0.2;
    initVy[i] = Math.sin(fi * 0.9) * 0.2;
    initVz[i] = Math.cos(fi * 1.3) * 0.1;
    mass[i] = 0.5 + (i % 5) * 0.25;
  }

  return (steps) => {
    const bx = new Float64Array(initX);
    const by = new Float64Array(initY);
    const bz = new Float64Array(initZ);
    const vx = new Float64Array(initVx);
    const vy = new Float64Array(initVy);
    const vz = new Float64Array(initVz);
    const dt = 0.01;

    for (let s = 0; s < steps; s++) {
      for (let i = 0; i < 24; i++) {
        const bix = bx[i];
        const biy = by[i];
        const biz = bz[i];
        let bvx = vx[i];
        let bvy = vy[i];
        let bvz = vz[i];
        const bm = mass[i];
        for (let j = i + 1; j < 24; j++) {
          const dx = bix - bx[j];
          const dy = biy - by[j];
          const dz = biz - bz[j];
          const d2 = dx * dx + dy * dy + dz * dz + 0.01;
          const inv = 1.0 / Math.sqrt(d2);
          const mag = dt * inv * inv * inv;
          const mj = mass[j];
          bvx -= dx * mj * mag;
          bvy -= dy * mj * mag;
          bvz -= dz * mj * mag;
          vx[j] += dx * bm * mag;
          vy[j] += dy * bm * mag;
          vz[j] += dz * bm * mag;
        }
        vx[i] = bvx;
        vy[i] = bvy;
        vz[i] = bvz;
      }
      for (let i = 0; i < 24; i++) {
        bx[i] += dt * vx[i];
        by[i] += dt * vy[i];
        bz[i] += dt * vz[i];
      }
    }

    let e = 0.0;
    for (let i = 0; i < 24; i++) {
      const ke = 0.5 * mass[i] * (vx[i] * vx[i] + vy[i] * vy[i] + vz[i] * vz[i]);
      const pos = Math.abs(bx[i]) + Math.abs(by[i]) + Math.abs(bz[i]);
      e = (e + ke) + pos * 0.01;
    }
    let r = Math.floor(e * 1000.0) % 1000003;
    if (r < 0) r += 1000003;
    return r | 0;
  };
};
