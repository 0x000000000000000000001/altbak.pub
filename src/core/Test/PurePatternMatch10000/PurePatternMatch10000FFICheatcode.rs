// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

#[derive(Clone, Copy)]
struct Op {
    tag: u8,
    a: i32,
    b: i32,
    c: i32,
}

pub fn Test_PurePatternMatch10000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut ops = Vec::with_capacity(len);
        for i in 0..len {
            let ii = i as i32;
            let op = match ii % 6 {
                0 => Op { tag: 0, a: ii % 97, b: 0, c: 0 },
                1 => Op { tag: 1, a: ii % 53, b: 0, c: 0 },
                2 => Op { tag: 2, a: ii % 41, b: ii % 29, c: 0 },
                3 => Op { tag: 3, a: ii % 83, b: ii % 19, c: 0 },
                4 => Op { tag: 4, a: ii % 17, b: (ii % 13) + 1, c: 0 },
                _ => Op { tag: 5, a: ii % 3, b: ii % 61, c: ii % 37 },
            };
            ops.push(op);
        }
        let ops = std::rc::Rc::new(ops);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(ops.len());
            let mut acc = 0_i32;
            for op in &ops[..k] {
                match op.tag {
                    0 => acc += op.a,
                    1 => acc -= op.a,
                    2 => acc += op.a + op.b,
                    3 => acc += op.a - op.b,
                    4 => acc += op.a * op.b,
                    _ => {
                        if op.a == 0 {
                            acc += op.b;
                        } else {
                            acc += op.c;
                        }
                    }
                }
            }
            acc as i64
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
