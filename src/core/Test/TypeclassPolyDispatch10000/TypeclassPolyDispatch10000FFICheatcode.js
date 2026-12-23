// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const ints = new Int32Array(size);
  const nums = new Float64Array(size);
  const px = new Int32Array(size), py = new Int32Array(size);
  for (let i = 0; i < size; i++) {
    ints[i] = (i * 13 + 5) % 97;
    nums[i] = (i % 2 === 0 ? 1.5 : 0.5) + (i % 5 === 0 ? 2.0 : 0.25);
    px[i] = i % 53;
    py[i] = (i * 7) % 41;
  }
  return count => {
    let s1 = 0, s2 = 0.0, s3 = 0, sx = 0, sy = 0;
    for (let i = 0; i < count; i++) {
      s1 += ints[i];
      s2 += nums[i];
      s3 += ints[i];
      sx = (sx + px[i]) % 1000003;
      sy = (sy + py[i]) % 1000003;
    }
    return ((s1 % 1000003) + (Math.floor(s2) % 1000003) + (s3 % 1000003) + ((sx + sy) % 1000003)) % 1000003;
  };
};
