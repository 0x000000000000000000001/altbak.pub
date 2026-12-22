// FP-style native JS implementation; preparation is outside the timed action.

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };
  const runST = (f) => f();
  const peekOr = (idx, arr) => (idx >= 0 && idx < arr.length ? arr[idx] : 0);
  const poke = (idx, val, arr) => {
    if (idx >= 0 && idx < arr.length) {
      arr[idx] = val;
    }
  };

  const insertWord = (pos, wlen, word, node, nextNode, children, counts) => {
    if (pos >= wlen) return nextNode;
    const ch = peekOr(pos, word);
    const slot = node * 8 + ch;
    const nxt = peekOr(slot, children);
    if (nxt === -1) {
      const allocated = nextNode;
      poke(slot, allocated, children);
      poke(allocated, 1, counts);
      return insertWord(pos + 1, wlen, word, allocated, nextNode + 1, children, counts);
    }
    const c = peekOr(nxt, counts);
    poke(nxt, c + 1, counts);
    return insertWord(pos + 1, wlen, word, nxt, nextNode, children, counts);
  };

  const scoreWord = (pos, wlen, word, node, acc, children, counts) => {
    if (pos >= wlen) return acc;
    const ch = peekOr(pos, word);
    const nxt = peekOr(node * 8 + ch, children);
    if (nxt === -1) return acc;
    const c = peekOr(nxt, counts);
    return scoreWord(pos + 1, wlen, word, nxt, acc + c, children, counts);
  };

  const trieScores = (words) =>
    runST(() => {
      const maxNodes = 6000;
      const children = new Array(maxNodes * 8).fill(-1);
      const counts = new Array(maxNodes).fill(0);
      let nextNode = 1;
      for (let i = 0; i < words.length; i++) {
        const w = words[i];
        nextNode = insertWord(0, w.length, w, 0, nextNode, children, counts);
      }
      return words.reduce((acc, w) => {
        const s = scoreWord(0, w.length, w, 0, 0, children, counts);
        return mod(acc * 7 + s, 1000003);
      }, 0);
    });

  const words = [];
  for (let i = 0; i < size; i++) {
    const wlen = 4 + mod(i, 5);
    const w = [];
    for (let j = 0; j < wlen; j++) {
      w.push(mod(i * (j + 3) + j * 5 + 1, 8));
    }
    words.push(w);
  }

  return (count) => {
    const slice = count === words.length ? words : words.slice(0, count);
    return trieScores(slice) | 0;
  };
};
