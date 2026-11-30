// Imperative native implementation; preparation is outside the timed action.
export const makeAction = _size => () => {
  const paK = new Array(500), paV = new Int32Array(500);
  const pbK = new Array(500), pbV = new Int32Array(500);
  const qs = new Array(1000);
  for (let i = 0; i < 500; i++) {
    paK[i] = "key_" + ((i * 37) % 500); paV[i] = i + 1;
    pbK[i] = "key_" + (250 + ((i * 41) % 500)); pbV[i] = i * 2 + 3;
  }
  for (let i = 0; i < 1000; i++) qs[i] = "key_" + ((i * 53) % 800);
  return _count => {
    const m = new Map();
    for (let i = 0; i < 500; i++) m.set(paK[i], (m.get(paK[i]) || 0) + paV[i]);
    for (let i = 0; i < 500; i++) m.set(pbK[i], (m.get(pbK[i]) || 0) + pbV[i]);
    let foldSum = 0;
    for (const [k, v] of m) {
      if (k.length >= 5 && (v & 1) === 1) foldSum = (foldSum + k.length + v) % 1000003;
      else m.delete(k);
    }
    let hitSum = 0;
    for (let i = 0; i < 1000; i++) hitSum += m.get(qs[i]) || 0;
    return (hitSum + foldSum) % 1000003;
  };
};
