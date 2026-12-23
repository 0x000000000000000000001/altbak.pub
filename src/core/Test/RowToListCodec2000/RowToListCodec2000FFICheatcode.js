// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => (n) => {
  let id = 11;
  let active = true;
  let priority = 5;
  let hasBonus = true;
  let bonus = 19;
  let score = 42;
  let delta = 9;
  let cap = 500;
  let tag = 3;
  let acc = 0;

  for (let i = 0; i < n; i++) {
    const d = (i * 5 + 1) % 53;
    const nId = (id + d + 3) % 1000003;
    const nTag = (tag + d + 3) % 1000003;
    const nActive = (d & 1) === 1 ? !active : active;
    const nPriority = (priority + d + 3) % 1000003;
    let nHasBonus;
    let nBonus;
    if (!hasBonus) {
      nHasBonus = true;
      nBonus = d % 97;
    } else if ((bonus + d) % 7 === 0) {
      nHasBonus = false;
      nBonus = 0;
    } else {
      nHasBonus = true;
      nBonus = (bonus + d + 5) % 251;
    }
    const nScore = (score + d + 3) % 1000003;
    const nDelta = (delta + d + 3) % 1000003;
    const nCap = (cap + d + 3) % 1000003;

    const same =
      id === nId &&
      active === nActive &&
      priority === nPriority &&
      hasBonus === nHasBonus &&
      bonus === nBonus &&
      score === nScore &&
      delta === nDelta &&
      cap === nCap &&
      tag === nTag
        ? 1
        : 0;

    id = nId;
    active = nActive;
    priority = nPriority;
    hasBonus = nHasBonus;
    bonus = nBonus;
    score = nScore;
    delta = nDelta;
    cap = nCap;
    tag = nTag;

    const hBonus = hasBonus ? (((bonus * 31 + 17) % 1000003) * 3 + 11) % 1000003 : 7;
    const hActive = active ? 1231 : 1237;

    let hf = (17 * 37 + ((8 * 131 + ((priority * 31 + 17) % 1000003)) % 1000003)) % 1000003;
    hf = (hf * 37 + ((5 * 131 + hBonus) % 1000003)) % 1000003;
    hf = (hf * 37 + ((6 * 131 + hActive) % 1000003)) % 1000003;

    let hm = (17 * 37 + ((5 * 131 + ((score * 31 + 17) % 1000003)) % 1000003)) % 1000003;
    hm = (hm * 37 + ((5 * 131 + ((delta * 31 + 17) % 1000003)) % 1000003)) % 1000003;
    hm = (hm * 37 + ((3 * 131 + ((cap * 31 + 17) % 1000003)) % 1000003)) % 1000003;

    let hp = (17 * 37 + ((3 * 131 + ((tag * 31 + 17) % 1000003)) % 1000003)) % 1000003;
    hp = (hp * 37 + ((7 * 131 + hm) % 1000003)) % 1000003;
    hp = (hp * 37 + ((2 * 131 + ((id * 31 + 17) % 1000003)) % 1000003)) % 1000003;
    hp = (hp * 37 + ((5 * 131 + hf) % 1000003)) % 1000003;

    acc = (acc + hp + same) % 1000003;
  }
  return acc;
};
