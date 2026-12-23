// Imperative native JS implementation; preparation is outside the timed action.

export const makeAction = (_size) => () => {
  const mul = 17;
  const bias = 31;
  const limit = 650;

  return (n) => {
    let balance = 100;
    let feeAcc = 0;
    let txCount = 0;
    let streak = 1;

    for (let i = 0; i < n; i++) {
      const amount = (i * mul + bias + txCount * 7) % 1009;
      const fee = (amount + streak * 3) % 41;
      if (amount > limit && i % 5 === 0) {
        const code = (amount - limit) % 251;
        feeAcc = (feeAcc + code + 1) % 1000003;
        streak = 0;
      } else {
        balance = (balance + amount) % 1000003;
        feeAcc = (feeAcc + fee) % 1000003;
        txCount++;
        if (i % 3 === 0) {
          const bonus = (streak * mul + fee + bias) % 97;
          balance = (balance + bonus) % 1000003;
          streak++;
        }
      }
    }
    return (balance + feeAcc * 3 + txCount * 7 + streak * 13) % 1000003;
  };
};
