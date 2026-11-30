// Imperative native implementation; preparation is outside the timed action.
export const makeAction = n => () => {
  const adj = new Int32Array(n * 3);
  for (let u = 0; u < n; u++) {
    adj[u * 3] = (u * 3 + 1) % n;
    adj[u * 3 + 1] = (u * 7 + 5) % n;
    adj[u * 3 + 2] = (u + 13) % n;
  }
  return count => {
    const vis = new Uint8Array(count);
    const qNode = new Int32Array(count), qDepth = new Int32Array(count);
    let head = 0, tail = 0, acc = 0;
    vis[0] = 1; qNode[tail] = 0; qDepth[tail] = 0; tail++;
    while (head < tail) {
      const node = qNode[head], depth = qDepth[head];
      head++;
      const base = node * 3;
      for (let k = 0; k < 3; k++) {
        const nxt = adj[base + k];
        if (!vis[nxt]) {
          vis[nxt] = 1;
          qNode[tail] = nxt; qDepth[tail] = depth + 1; tail++;
        }
      }
      acc = (acc + node * 17 + depth * 31) % 1000003;
    }
    return acc;
  };
};
