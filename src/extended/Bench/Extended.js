export const consumeResult = expected => result => () => {
  globalThis.polypursExtendedResult = result;
  if (result !== expected) throw new Error("Unstable extended benchmark result");
};
