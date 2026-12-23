// FP-style native JS implementation; preparation is outside the timed action.

class FpOp {
  constructor(tag, arg = 0) {
    this.tag = tag;
    this.arg = arg;
  }
}

class FpState {
  constructor(pc, sp) {
    this.pc = pc;
    this.sp = sp;
  }
}

class FpStep {
  constructor(done, next, res) {
    this.done = done;
    this.next = next;
    this.res = res;
  }
}

export const makeAction = (size) => () => {
  const mod = (a, b) => {
    const r = a % b;
    return r < 0 ? r + b : r;
  };

  const peekOr = (idx, arr) => (idx >= 0 && idx < arr.length ? arr[idx] : 0);

  const poke = (idx, val, arr) => {
    if (idx >= 0 && idx < arr.length) {
      arr[idx] = val;
    }
  };

  const tailRec = (f, init) => {
    let st = init;
    while (true) {
      const r = f(st);
      if (r.done) {
        return r.res;
      }
      st = r.next;
    }
  };

  // Tags: 0=Push, 1=Add, 2=Sub, 3=Mul, 4=Mod, 5=Dup, 6=Swap, 7=Load, 8=Store, 9=Jnz, 10=Halt
  const prog = [
    new FpOp(0, size), new FpOp(8, 0),
    new FpOp(0, 1), new FpOp(8, 1),
    new FpOp(0, 2), new FpOp(8, 2),
    new FpOp(0, 0), new FpOp(8, 3),
    new FpOp(7, 1), new FpOp(7, 2), new FpOp(1), new FpOp(4, 1000003), new FpOp(5),
    new FpOp(7, 3), new FpOp(1), new FpOp(4, 1000003), new FpOp(8, 3),
    new FpOp(7, 2), new FpOp(8, 1),
    new FpOp(8, 2),
    new FpOp(7, 1), new FpOp(7, 2), new FpOp(6), new FpOp(2), new FpOp(0, 1000003), new FpOp(1), new FpOp(4, 1000003),
    new FpOp(7, 3), new FpOp(1), new FpOp(4, 1000003), new FpOp(8, 3),
    new FpOp(7, 0), new FpOp(0, 1), new FpOp(2), new FpOp(5), new FpOp(8, 0),
    new FpOp(9, 8),
    new FpOp(7, 3), new FpOp(10),
  ];
  const progLen = prog.length;

  return (_count) => {
    const stack = new Array(64).fill(0);
    const regs = new Array(8).fill(0);
    return tailRec((st) => {
      if (st.pc < 0 || st.pc >= progLen) {
        return new FpStep(true, null, peekOr(3, regs));
      }
      const op = prog[st.pc];
      switch (op.tag) {
        case 10:
          return new FpStep(true, null, st.sp > 0 ? peekOr(st.sp - 1, stack) : peekOr(3, regs));
        case 0:
          poke(st.sp, op.arg, stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp + 1), 0);
        case 1: {
          const b = peekOr(st.sp - 1, stack);
          const a = peekOr(st.sp - 2, stack);
          poke(st.sp - 2, a + b, stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp - 1), 0);
        }
        case 2: {
          const b = peekOr(st.sp - 1, stack);
          const a = peekOr(st.sp - 2, stack);
          poke(st.sp - 2, a - b, stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp - 1), 0);
        }
        case 3: {
          const b = peekOr(st.sp - 1, stack);
          const a = peekOr(st.sp - 2, stack);
          poke(st.sp - 2, Math.imul(a, b), stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp - 1), 0);
        }
        case 4: {
          const a = peekOr(st.sp - 1, stack);
          poke(st.sp - 1, mod(a, op.arg), stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp), 0);
        }
        case 5: {
          const a = peekOr(st.sp - 1, stack);
          poke(st.sp, a, stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp + 1), 0);
        }
        case 6: {
          const b = peekOr(st.sp - 1, stack);
          const a = peekOr(st.sp - 2, stack);
          poke(st.sp - 2, b, stack);
          poke(st.sp - 1, a, stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp), 0);
        }
        case 7: {
          const v = peekOr(op.arg, regs);
          poke(st.sp, v, stack);
          return new FpStep(false, new FpState(st.pc + 1, st.sp + 1), 0);
        }
        case 8: {
          const v = peekOr(st.sp - 1, stack);
          poke(op.arg, v, regs);
          return new FpStep(false, new FpState(st.pc + 1, st.sp - 1), 0);
        }
        case 9: {
          const v = peekOr(st.sp - 1, stack);
          return new FpStep(false, new FpState(v !== 0 ? op.arg : st.pc + 1, st.sp - 1), 0);
        }
        default:
          return new FpStep(true, null, peekOr(3, regs));
      }
    }, new FpState(0, 0));
  };
};
