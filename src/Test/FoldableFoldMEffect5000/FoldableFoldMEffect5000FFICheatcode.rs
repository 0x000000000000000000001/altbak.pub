// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_FoldableFoldMEffect5000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut xs = Vec::with_capacity(len);
        for i in 0..len {
            xs.push(((i as i64) * 23 + 7) % 997);
        }
        let xs = std::rc::Rc::new(xs);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(xs.len());
            let mut r = 0_i64;
            for i in 0..k {
                r = (r + (i as i64) * 3) % 1_000_003;
            }
            for i in 0..k {
                r = (r + xs[i]) % 1_000_003;
            }
            let mut e_res = 0_i64;
            for i in 0..k {
                if xs[i] < 0 {
                    e_res = -1;
                    break;
                }
                e_res = (e_res + xs[i] * 5) % 1_000_003;
            }
            let mut eff_res = 0_i64;
            let r17 = r % 17;
            for i in 0..k {
                eff_res = (eff_res + xs[i] + r17) % 1_000_003;
            }
            (e_res + eff_res + r) % 1_000_003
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
