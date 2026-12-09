// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_FoldableTraverseWithIndex10000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut input = Vec::with_capacity(len);
        for i in 0..len {
            input.push((i + 1) as i64);
        }
        let input = std::rc::Rc::new(input);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(input.len());
            let mut out = vec![0_i64; k];
            for i in 0..k {
                let x = input[i];
                if x <= 0 {
                    return -1;
                }
                out[i] = x + (i as i64) % 7;
            }
            let mut total = 0_i64;
            for (i, &v) in out.iter().enumerate() {
                total += (1 + ((i as i64) & 1)) * v;
            }
            total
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
