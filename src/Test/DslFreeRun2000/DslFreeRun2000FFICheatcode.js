// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  return (count) => {
    let st = 17;
    let em = 0;
    for (let x = 0; x < count; x++) {
      st = (st + x * 3 + 7) % 1000003;
      if ((x & 3) === 0) {
        em = (em * 31 + st) % 1000003;
      }
    }
    return (st * 7 + em) % 1000003;
  };
};
