// FP-style native implementation; preparation is outside the timed action.
const mkOp = i => {
  switch (i % 6) {
    case 0: return { tag: "Lit", a: i % 97 };
    case 1: return { tag: "Neg", a: i % 53 };
    case 2: return { tag: "Add", a: i % 41, b: i % 29 };
    case 3: return { tag: "Sub", a: i % 83, b: i % 19 };
    case 4: return { tag: "Mul", a: i % 17, b: (i % 13) + 1 };
    default: return { tag: "Select", a: i % 3, b: i % 61, c: i % 37 };
  }
};
const evalOp = op => {
  switch (op.tag) {
    case "Lit": return op.a;
    case "Neg": return -op.a;
    case "Add": return op.a + op.b;
    case "Sub": return op.a - op.b;
    case "Mul": return op.a * op.b;
    default: return op.a === 0 ? op.b : op.c;
  }
};
export const makeAction = size => () => {
  const ops = Array.from({ length: size }, (_, i) => mkOp(i));
  return count => {
    const slice = count === ops.length ? ops : ops.slice(0, count);
    return slice.reduce((acc, op) => acc + evalOp(op), 0);
  };
};
