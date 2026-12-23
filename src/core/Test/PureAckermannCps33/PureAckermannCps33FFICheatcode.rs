// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_PureAckermannCps33FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let mut buf = [0_i64; 128];
            let mut sp = 1_usize;
            buf[0] = count;
            let mut spill: Vec<i64> = Vec::new();
            let mut n = 3_i64;
            loop {
                let m = if !spill.is_empty() {
                    spill.pop().unwrap()
                } else if sp > 0 {
                    sp -= 1;
                    buf[sp]
                } else {
                    break;
                };
                if m == 0 {
                    n += 1;
                } else if n == 0 {
                    if spill.is_empty() && sp < buf.len() {
                        buf[sp] = m - 1;
                        sp += 1;
                    } else {
                        if spill.is_empty() {
                            spill.extend_from_slice(&buf[..sp]);
                            sp = 0;
                        }
                        spill.push(m - 1);
                    }
                    n = 1;
                } else {
                    if spill.is_empty() && sp + 2 <= buf.len() {
                        buf[sp] = m - 1;
                        buf[sp + 1] = m;
                        sp += 2;
                    } else {
                        if spill.is_empty() {
                            spill.extend_from_slice(&buf[..sp]);
                            sp = 0;
                        }
                        spill.push(m - 1);
                        spill.push(m);
                    }
                    n -= 1;
                }
            }
            n
        }));
        let action_dyn = action.clone();
        purust_core::Value::mk_typed_func::<purust_core::Func1<i64, i64>>(
            purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(
                move |c: crate::UnknownType| crate::mk_int(action_dyn(c.unwrap_int())),
            ))),
            action,
        )
    })))
}
