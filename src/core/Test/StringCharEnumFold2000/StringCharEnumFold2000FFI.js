// FP-style native implementation; preparation is outside the timed action.
const transformCode = code =>
  (code >= 97 && code <= 122) ? code - 32 :
  (code >= 65 && code <= 90) ? code + 32 :
  (code >= 224 && code <= 246) ? code - 32 : code;
export const makeAction = reps => () => {
  const big = "Hello_World_0123_éàü_PureScript_".repeat(reps);
  return _count => {
    const chars = Array.from(big, c => String.fromCharCode(transformCode(c.charCodeAt(0))));
    const rebuilt = chars.join("");
    let hash = 0;
    for (let i = 0; i < rebuilt.length; i++) hash = (hash * 31 + rebuilt.charCodeAt(i)) % 1000003;
    return (hash + rebuilt.length) % 1000003;
  };
};
