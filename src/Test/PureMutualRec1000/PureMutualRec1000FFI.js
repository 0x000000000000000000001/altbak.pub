// FP-style native implementation; preparation is outside the timed action.
const stepA = (n, acc) => n === 0 ? acc : stepB(n - 1, (acc + n) % 1000003);
const stepB = (n, acc) => n === 0 ? acc : stepC(n - 1, (acc + n * 2 + 1) % 1000003);
const stepC = (n, acc) => n === 0 ? acc : stepA(n - 1, (acc + (n % 17) + 3) % 1000003);
const runRounds = (r, depth, total) => r === 0 ? total : runRounds(r - 1, depth, total + stepA(depth, r));
export const makeAction = _size => () => count => runRounds(10, count, 0);
