// FP-style native JS implementation (immutable nested records & field codecs); preparation is outside the timed action.

const hashInt = (x) => (x * 31 + 17) % 1000003;
const hashBool = (b) => (b ? 1231 : 1237);
const hashMaybe = (has, v) => (has ? (hashInt(v) * 3 + 11) % 1000003 : 7);

const combine = (hTail, keyLen, fieldHash) => {
  const hHead = (keyLen * 131 + fieldHash) % 1000003;
  return (hTail * 37 + hHead) % 1000003;
};

const hashFlags = (f) => {
  let h = 17;
  h = combine(h, 'priority'.length, hashInt(f.priority));
  h = combine(h, 'bonus'.length, hashMaybe(f.hasBonus, f.bonus));
  h = combine(h, 'active'.length, hashBool(f.active));
  return h;
};

const hashMetrics = (m) => {
  let h = 17;
  h = combine(h, 'score'.length, hashInt(m.score));
  h = combine(h, 'delta'.length, hashInt(m.delta));
  h = combine(h, 'cap'.length, hashInt(m.cap));
  return h;
};

const hashPayload = (p) => {
  let h = 17;
  h = combine(h, 'tag'.length, hashInt(p.tag));
  h = combine(h, 'metrics'.length, hashMetrics(p.metrics));
  h = combine(h, 'id'.length, hashInt(p.id));
  h = combine(h, 'flags'.length, hashFlags(p.flags));
  return h;
};

const eqPayload = (a, b) =>
  a.id === b.id &&
  a.tag === b.tag &&
  a.flags.active === b.flags.active &&
  a.flags.priority === b.flags.priority &&
  a.flags.hasBonus === b.flags.hasBonus &&
  a.flags.bonus === b.flags.bonus &&
  a.metrics.score === b.metrics.score &&
  a.metrics.delta === b.metrics.delta &&
  a.metrics.cap === b.metrics.cap;

const stepInt = (d, x) => (x + d + 3) % 1000003;
const stepBool = (d, b) => (d % 2 === 1 ? !b : b);
const stepMaybe = (d, has, v) => {
  if (!has) return [true, d % 97];
  if ((v + d) % 7 === 0) return [false, 0];
  return [true, (v + d + 5) % 251];
};

const stepPayload = (d, cur) => {
  const [hasB, bVal] = stepMaybe(d, cur.flags.hasBonus, cur.flags.bonus);
  return {
    id: stepInt(d, cur.id),
    flags: {
      active: stepBool(d, cur.flags.active),
      priority: stepInt(d, cur.flags.priority),
      hasBonus: hasB,
      bonus: bVal,
    },
    metrics: {
      score: stepInt(d, cur.metrics.score),
      delta: stepInt(d, cur.metrics.delta),
      cap: stepInt(d, cur.metrics.cap),
    },
    tag: stepInt(d, cur.tag),
  };
};

export const makeAction = (_size) => () => {
  const p0 = {
    id: 11,
    flags: { active: true, priority: 5, hasBonus: true, bonus: 19 },
    metrics: { score: 42, delta: 9, cap: 500 },
    tag: 3,
  };

  return (n) => {
    let cur = p0;
    let acc = 0;
    for (let i = 0; i < n; i++) {
      const d = (i * 5 + 1) % 53;
      const next = stepPayload(d, cur);
      const same = eqPayload(cur, next) ? 1 : 0;
      const h = hashPayload(next);
      acc = (acc + h + same) % 1000003;
      cur = next;
    }
    return acc;
  };
};
