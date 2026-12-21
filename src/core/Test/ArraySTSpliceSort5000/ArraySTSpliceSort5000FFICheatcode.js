// Imperative native implementation; preparation is outside the timed action.
export const makeAction = size => () => {
  const xs = Array.from({ length: size }, (_, i) => (i * 79 + 17) % 5000);
  return _count => {
    const st = xs.slice();
    for (let i = 0; i < 50; i++) {
      const idx = i * 50;
      st.splice(idx, 2, idx + 1, idx + 2, idx + 3);
    }
    st.splice(-5, 2, 999, 998);
    st.splice(999999, 5, 777);
    for (let i = 0; i < 500; i++) st[i * 7] = (i * 53 + 11) % 1000;
    st.push(42);
    st.sort((a, b) => a - b);
    let acc = 0;
    for (let i = 0; i < st.length; i++) acc = (acc * 3 + st[i]) % 1000003;
    return acc;
  };
};
