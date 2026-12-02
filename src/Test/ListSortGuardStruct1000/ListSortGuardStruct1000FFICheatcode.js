export const makeAction = size => () => {
  const items = Array.from({ length: size }, (_, i) => ({
    id: i,
    name: "mod_" + i,
    weight: (i * 17 + 3) % 97,
    tag: i % 7,
    deps: i === 0 ? [] : i === 1 ? [0] : i < 5 ? [i - 1, i - 2] : [i - 1, i - 2, (i * 7) % i, (i * 13 + 1) % i],
  }));
  return count => {
    const visited = new Uint8Array(count);
    const stk = [];
    for (let i = count - 1; i >= 0; i--) stk.push(i);
    let acc = 0;
    while (stk.length > 0) {
      const top = stk.pop();
      if (typeof top !== "number") {
        acc = (acc * 31 + top.id * 7 + top.weight + top.tag) % 1000003;
      } else if (top >= 0 && top < count && !visited[top]) {
        visited[top] = 1;
        const it = items[top];
        stk.push(it);
        for (let j = it.deps.length - 1; j >= 0; j--) stk.push(it.deps[j]);
      }
    }
    return acc;
  };
};
