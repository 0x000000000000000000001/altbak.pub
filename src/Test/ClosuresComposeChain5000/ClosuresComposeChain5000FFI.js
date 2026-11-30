// FP-style native implementation; preparation is outside the timed action.
const makeStage = cfg => x => ((x * cfg.a + cfg.b) ^ cfg.c) & 1048575;
export const makeAction = size => () => {
  const stages = Array.from({ length: size }, (_, i) => ({ a: (i * 7 + 3) % 19 + 1, b: (i * 13 + 5) % 97, c: (i * 29 + 11) % 251 }));
  return _count => {
    const pipeline = stages.reduce((acc, cfg) => {
      const f = makeStage(cfg);
      return x => f(acc(x));
    }, x => x);
    let acc = 7;
    for (let k = 10; k > 0; k--) acc = (acc + pipeline(acc + k)) % 1000003;
    return acc;
  };
};
