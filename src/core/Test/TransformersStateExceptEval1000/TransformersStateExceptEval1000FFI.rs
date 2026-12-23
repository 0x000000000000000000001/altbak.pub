// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct VmState {
    r0: i64,
    r1: i64,
    acc: i64,
}

fn vm_step(st: VmState, op: i64) -> Result<VmState, &'static str> {
    match op % 5 {
        0 => Ok(VmState {
            r0: (st.r0 + op * 3 + 7) % 1000003,
            r1: st.r1,
            acc: (st.acc + st.r0) % 1000003,
        }),
        1 => Ok(VmState {
            r0: st.r0,
            r1: (st.r1 + st.r0 + 11) % 1000003,
            acc: (st.acc + st.r1) % 1000003,
        }),
        2 => Ok(VmState {
            r0: (st.r0 * 3 + st.r1 + 1) % 1000003,
            r1: st.r1,
            acc: st.acc,
        }),
        3 => {
            let inner: Result<VmState, &'static str> = if op % 15 == 3 {
                Err("trap")
            } else {
                Ok(VmState {
                    r0: st.r0,
                    r1: st.r1,
                    acc: (st.acc + op) % 1000003,
                })
            };
            inner.or_else(|_| {
                Ok(VmState {
                    r0: st.r0,
                    r1: st.r1,
                    acc: (st.acc + 17) % 1000003,
                })
            })
        }
        _ => Ok(VmState {
            r0: st.r1,
            r1: st.r0,
            acc: (st.acc + st.r0 + st.r1) % 1000003,
        }),
    }
}

pub fn Test_TransformersStateExceptEval1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let ops: std::rc::Rc<Vec<i64>> = std::rc::Rc::new(
            (0..n.max(0))
                .map(|i| (i * 37 + 13) % 997)
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &ops[..(count.max(0) as usize).min(ops.len())];
            let res = slice.iter().try_fold(
                VmState {
                    r0: 42,
                    r1: 43,
                    acc: 0,
                },
                |st, &op| vm_step(st, op),
            );
            match res {
                Ok(st) => (st.acc + st.r0 * 7 + st.r1 * 13) % 1000003,
                Err(_) => -1,
            }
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
