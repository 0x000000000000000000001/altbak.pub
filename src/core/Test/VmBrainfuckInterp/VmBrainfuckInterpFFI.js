// FP-style native JS implementation; preparation is outside the timed action.

class FpInstr {
  constructor(tag, target = 0) {
    this.tag = tag;
    this.target = target;
  }
}

class FpState {
  constructor(pc, dp, acc) {
    this.pc = pc;
    this.dp = dp;
    this.acc = acc;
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

  // Tags: 0=IncPtr, 1=DecPtr, 2=IncByte, 3=DecByte, 4=Emit, 5=JmpZ, 6=JmpNZ
  const parseLoop = (src, i, n, ops, stk) => {
    if (i >= n) {
      return;
    }
    switch (src[i]) {
      case '>':
        ops.push(new FpInstr(0));
        break;
      case '<':
        ops.push(new FpInstr(1));
        break;
      case '+':
        ops.push(new FpInstr(2));
        break;
      case '-':
        ops.push(new FpInstr(3));
        break;
      case '.':
        ops.push(new FpInstr(4));
        break;
      case '[': {
        const pos = ops.length;
        stk.push(pos);
        ops.push(new FpInstr(5, 0));
        break;
      }
      case ']':
        if (stk.length > 0) {
          const openPos = stk.pop();
          const pos = ops.length;
          ops[openPos] = new FpInstr(5, pos);
          ops.push(new FpInstr(6, openPos));
        }
        break;
    }
    parseLoop(src, i + 1, n, ops, stk);
  };

  const parseBf = (src) => {
    const ops = [];
    const stk = [];
    parseLoop(src, 0, src.length, ops, stk);
    return ops;
  };

  const execBf = (code) => {
    const tape = new Array(256).fill(0);
    const n = code.length;
    return tailRec((st) => {
      if (st.pc < 0 || st.pc >= n) {
        return new FpStep(true, null, st.acc);
      }
      const instr = code[st.pc];
      switch (instr.tag) {
        case 0:
          return new FpStep(false, new FpState(st.pc + 1, st.dp + 1, st.acc), 0);
        case 1:
          return new FpStep(false, new FpState(st.pc + 1, st.dp - 1, st.acc), 0);
        case 2: {
          const v = peekOr(st.dp, tape);
          poke(st.dp, (v + 1) % 256, tape);
          return new FpStep(false, new FpState(st.pc + 1, st.dp, st.acc), 0);
        }
        case 3: {
          const v = peekOr(st.dp, tape);
          poke(st.dp, (v + 255) % 256, tape);
          return new FpStep(false, new FpState(st.pc + 1, st.dp, st.acc), 0);
        }
        case 4: {
          const v = peekOr(st.dp, tape);
          return new FpStep(false, new FpState(st.pc + 1, st.dp, (st.acc * 31 + v) % 1000003), 0);
        }
        case 5: {
          const v = peekOr(st.dp, tape);
          return new FpStep(false, new FpState(v === 0 ? instr.target + 1 : st.pc + 1, st.dp, st.acc), 0);
        }
        case 6: {
          const v = peekOr(st.dp, tape);
          return new FpStep(false, new FpState(v !== 0 ? instr.target + 1 : st.pc + 1, st.dp, st.acc), 0);
        }
        default:
          return new FpStep(true, null, st.acc);
      }
    }, new FpState(0, 0, 0));
  };

  const src = '+++++++++++++++++++++++++[>++++++++++++++++++++++++++++++++++++++++[>+++>+<<-]>.[->>+<<]<<-]>.';
  return (_count) => execBf(parseBf(src));
};
