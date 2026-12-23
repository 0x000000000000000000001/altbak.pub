// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_EitherTraverse1000FFICheatcode_makeAction(size: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = size.max(0) as usize;
        let mut xs = Vec::with_capacity(len);
        for i in 0..len {
            xs.push((i + 1) as i64);
        }
        let xs = std::rc::Rc::new(xs);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            let mut out1 = vec![0_i64; k];
            let mut ok1 = true;
            for i in 0..k {
                if xs[i] > 2000 {
                    ok1 = false;
                    break;
                }
                out1[i] = xs[i] * 3 + 1;
            }
            let r1 = if ok1 {
                let mut acc = 0_i64;
                for &v in &out1 {
                    acc = (acc + v) % 1000003;
                }
                acc
            } else {
                -1
            };
            let mut ok2 = true;
            for i in 0..k {
                if xs[i] > 950 {
                    ok2 = false;
                    break;
                }
            }
            let r2 = if ok2 { k as i64 } else { 77 };
            r1 + r2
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
