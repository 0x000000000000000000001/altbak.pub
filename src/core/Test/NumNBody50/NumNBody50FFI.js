// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };
  const runST = (f) => f();
  const defaultBody = { x: 0.0, y: 0.0, z: 0.0, vx: 0.0, vy: 0.0, vz: 0.0, mass: 1.0 };
  const peekBody = (i, arr) => (i >= 0 && i < arr.length ? arr[i] : defaultBody);
  const pokeBody = (i, b, arr) => {
    if (i >= 0 && i < arr.length) {
      arr[i] = b;
    }
  };

  const pairInner = (dt, j, n, bi, bodies) => {
    if (j >= n) return bi;
    const bj = peekBody(j, bodies);
    const dx = bi.x - bj.x;
    const dy = bi.y - bj.y;
    const dz = bi.z - bj.z;
    const d2 = dx * dx + dy * dy + dz * dz + 0.01;
    const invDist = 1.0 / Math.sqrt(d2);
    const mag = dt * invDist * invDist * invDist;
    const bi2 = {
      x: bi.x,
      y: bi.y,
      z: bi.z,
      vx: bi.vx - dx * bj.mass * mag,
      vy: bi.vy - dy * bj.mass * mag,
      vz: bi.vz - dz * bj.mass * mag,
      mass: bi.mass,
    };
    const bj2 = {
      x: bj.x,
      y: bj.y,
      z: bj.z,
      vx: bj.vx + dx * bi.mass * mag,
      vy: bj.vy + dy * bi.mass * mag,
      vz: bj.vz + dz * bi.mass * mag,
      mass: bj.mass,
    };
    pokeBody(j, bj2, bodies);
    return pairInner(dt, j + 1, n, bi2, bodies);
  };

  const pairOuter = (dt, i, n, bodies) => {
    if (i >= n) return;
    const bi = peekBody(i, bodies);
    const bi2 = pairInner(dt, i + 1, n, bi, bodies);
    pokeBody(i, bi2, bodies);
    pairOuter(dt, i + 1, n, bodies);
  };

  const advance = (dt, i, n, bodies) => {
    if (i >= n) return;
    const b = peekBody(i, bodies);
    const b2 = {
      x: b.x + dt * b.vx,
      y: b.y + dt * b.vy,
      z: b.z + dt * b.vz,
      vx: b.vx,
      vy: b.vy,
      vz: b.vz,
      mass: b.mass,
    };
    pokeBody(i, b2, bodies);
    advance(dt, i + 1, n, bodies);
  };

  const stepLoop = (dt, s, maxS, n, bodies) => {
    if (s >= maxS) return;
    pairOuter(dt, 0, n, bodies);
    advance(dt, 0, n, bodies);
    stepLoop(dt, s + 1, maxS, n, bodies);
  };

  const energy = (i, n, acc, bodies) => {
    if (i >= n) return acc;
    const b = peekBody(i, bodies);
    const ke = 0.5 * b.mass * (b.vx * b.vx + b.vy * b.vy + b.vz * b.vz);
    const pos = Math.abs(b.x) + Math.abs(b.y) + Math.abs(b.z);
    return energy(i + 1, n, (acc + ke) + pos * 0.01, bodies);
  };

  const stepNBody = (dt, steps, initial) =>
    runST(() => {
      const n = initial.length;
      const bodies = initial.slice();
      stepLoop(dt, 0, steps, n, bodies);
      return energy(0, n, 0.0, bodies);
    });

  const bodies0 = [];
  for (let i = 0; i < 24; i++) {
    const fi = i + 1;
    bodies0.push({
      x: Math.sin(fi * 0.7) * 2.5,
      y: Math.cos(fi * 1.1) * 2.5,
      z: Math.sin(fi * 1.7) * 1.2,
      vx: Math.cos(fi * 0.5) * 0.2,
      vy: Math.sin(fi * 0.9) * 0.2,
      vz: Math.cos(fi * 1.3) * 0.1,
      mass: 0.5 + mod(i, 5) * 0.25,
    });
  }

  return (steps) => {
    const e = stepNBody(0.01, steps, bodies0);
    return mod(Math.floor(e * 1000.0), 1000003) | 0;
  };
};
