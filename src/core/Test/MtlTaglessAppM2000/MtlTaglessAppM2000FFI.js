// FP-style native JS implementation (monadic AppM combinators); preparation is outside the timed action.

const pure = (a) => (_cfg, st) => ({ ok: true, err: 0, val: a, state: st });

const bind = (m, f) => (cfg, st) => {
  const r = m(cfg, st);
  if (!r.ok) return { ok: false, err: r.err, val: null, state: null };
  return f(r.val)(cfg, r.state);
};

const ask = () => (cfg, st) => ({ ok: true, err: 0, val: cfg, state: st });

const get = () => (_cfg, st) => ({ ok: true, err: 0, val: st, state: st });

const put = (next) => (_cfg, _st) => ({ ok: true, err: 0, val: null, state: next });

const modify = (f) => (_cfg, st) => ({ ok: true, err: 0, val: null, state: f(st) });

const fail = (e) => (_cfg, _st) => ({ ok: false, err: e, val: null, state: null });

const catchErr = (m, handler) => (cfg, st) => {
  const r = m(cfg, st);
  if (r.ok) return r;
  return handler(r.err)(cfg, st);
};

const applyBonus = (delta) =>
  bind(ask(), (cfg) =>
    bind(get(), (st) => {
      const bonus = (st.streak * cfg.mul + delta + cfg.bias) % 97;
      return put({
        balance: (st.balance + bonus) % 1000003,
        feeAcc: st.feeAcc,
        txCount: st.txCount,
        streak: st.streak + 1,
      });
    }),
  );

const stepTx = (i) =>
  bind(ask(), (cfg) =>
    bind(get(), (st) => {
      const amount = (i * cfg.mul + cfg.bias + st.txCount * 7) % 1009;
      const fee = (amount + st.streak * 3) % 41;
      return bind(
        modify((s) => ({
          balance: (s.balance + amount) % 1000003,
          feeAcc: (s.feeAcc + fee) % 1000003,
          txCount: s.txCount + 1,
          streak: s.streak,
        })),
        () => {
          if (amount > cfg.limit && i % 5 === 0) {
            return fail((amount - cfg.limit) % 251);
          }
          if (i % 3 === 0) {
            return applyBonus(fee);
          }
          return pure(null);
        },
      );
    }),
  );

export const makeAction = (_size) => () => {
  const cfg0 = { mul: 17, bias: 31, limit: 650 };
  const st0 = { balance: 100, feeAcc: 0, txCount: 0, streak: 1 };

  return (n) => {
    let st = st0;
    for (let i = 0; i < n; i++) {
      const act = catchErr(stepTx(i), (code) =>
        modify((s) => ({
          balance: s.balance,
          feeAcc: (s.feeAcc + code + 1) % 1000003,
          txCount: s.txCount,
          streak: 0,
        })),
      );
      const r = act(cfg0, st);
      if (!r.ok) return r.err;
      st = r.state;
    }
    return (st.balance + st.feeAcc * 3 + st.txCount * 7 + st.streak * 13) % 1000003;
  };
};
