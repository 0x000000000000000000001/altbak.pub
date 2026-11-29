// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const tags = new Int32Array(size);
  const a = new Int32Array(size);
  const b = new Int32Array(size);
  const c = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    const t = i % 6;
    tags[i] = t;
    if (t === 0) a[i] = i % 97;
    else if (t === 1) a[i] = i % 53;
    else if (t === 2) { a[i] = i % 41; b[i] = i % 29; }
    else if (t === 3) { a[i] = i % 83; b[i] = i % 19; }
    else if (t === 4) { a[i] = i % 17; b[i] = (i % 13) + 1; }
    else { a[i] = i % 3; b[i] = i % 61; c[i] = i % 37; }
  }
  return count => {
    let acc = 0;
    for (let i = 0; i < count; i++) {
      switch (tags[i]) {
        case 0: acc += a[i]; break;
        case 1: acc -= a[i]; break;
        case 2: acc += a[i] + b[i]; break;
        case 3: acc += a[i] - b[i]; break;
        case 4: acc += a[i] * b[i]; break;
        default: acc += a[i] === 0 ? b[i] : c[i]; break;
      }
    }
    return acc;
  };
};
