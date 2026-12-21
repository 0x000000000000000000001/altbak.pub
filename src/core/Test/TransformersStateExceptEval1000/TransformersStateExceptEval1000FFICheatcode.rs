// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_TransformersStateExceptEval1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut ops = Vec::with_capacity(len);
        for i in 0..len as i64 {
            ops.push((i * 37 + 13) % 997);
        }
        let ops = std::rc::Rc::new(ops);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(ops.len());
            let mut r0 = 42_i64;
            let mut r1 = 43_i64;
            let mut acc = 0_i64;
            for i in 0..k {
                let op = ops[i];
                match op % 5 {
                    0 => {
                        let nr0 = (r0 + op * 3 + 7) % 1000003;
                        acc = (acc + r0) % 1000003;
                        r0 = nr0;
                    }
                    1 => {
                        let nr1 = (r1 + r0 + 11) % 1000003;
                        acc = (acc + r1) % 1000003;
                        r1 = nr1;
                    }
                    2 => {
                        r0 = (r0 * 3 + r1 + 1) % 1000003;
                    }
                    3 => {
                        if op % 15 == 3 {
                            acc = (acc + 17) % 1000003;
                        } else {
                            acc = (acc + op) % 1000003;
                        }
                    }
                    _ => {
                        acc = (acc + r0 + r1) % 1000003;
                        std::mem::swap(&mut r0, &mut r1);
                    }
                }
            }
            (acc + r0 * 7 + r1 * 13) % 1000003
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
