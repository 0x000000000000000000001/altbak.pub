// FP-style native JS implementation; preparation is outside the timed action.

class FpCmd {
  constructor(tag, arg = 0, k = null, next = null) {
    this.tag = tag;
    this.arg = arg;
    this.k = k;
    this.next = next;
  }
}

class FpFree {
  constructor(tag, val = 0, cmd = null, sub = null, cont = null) {
    this.tag = tag;
    this.val = val;
    this.cmd = cmd;
    this.sub = sub;
    this.cont = cont;
  }
}

class FpCont {
  constructor(k, rest) {
    this.k = k;
    this.rest = rest;
  }
}

export const makeAction = (size) => () => {
  // Free tags: 0=Pure, 1=Impure, 2=Bind
  // Cmd tags: 0=GetState, 1=PutState, 2=EmitVal
  const pure = (a) => new FpFree(0, a);

  const bindFree = (m, k) => new FpFree(2, 0, null, m, k);

  const getState = () => new FpFree(1, 0, new FpCmd(0, 0, pure));

  const putState = (s) => new FpFree(1, 0, new FpCmd(1, s, null, pure(s)));

  const emitVal = (v) => new FpFree(1, 0, new FpCmd(2, v, null, pure(v)));

  const stepProgram = (x) =>
    bindFree(getState(), (s) => {
      const sNext = (s + x * 3 + 7) % 1000003;
      return bindFree(putState(sNext), () =>
        x % 4 === 0 ? emitVal(sNext) : pure(sNext)
      );
    });

  const buildChain = (n, acc0) => {
    let acc = acc0;
    for (let i = 0; i < n; i++) {
      const idx = i;
      acc = bindFree(acc, () => stepProgram(idx));
    }
    return acc;
  };

  const runFree = (st0, em0, prog0) => {
    let st = st0;
    let em = em0;
    let prog = prog0;
    let stk = null;
    while (true) {
      if (prog.tag === 0) {
        if (stk === null) {
          return (st * 7 + em) % 1000003;
        }
        const k = stk.k;
        stk = stk.rest;
        prog = k(prog.val);
      } else if (prog.tag === 2) {
        stk = new FpCont(prog.cont, stk);
        prog = prog.sub;
      } else {
        const cmd = prog.cmd;
        if (cmd.tag === 0) {
          prog = cmd.k(st);
        } else if (cmd.tag === 1) {
          st = cmd.arg;
          prog = cmd.next;
        } else {
          em = (em * 31 + cmd.arg) % 1000003;
          prog = cmd.next;
        }
      }
    }
  };

  return (count) => {
    const prog = buildChain(count, pure(0));
    return runFree(17, 0, prog);
  };
};
