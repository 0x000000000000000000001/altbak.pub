// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ListPipeline10000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let m = (count.max(0) / 2) as usize;
            let mut arr = Vec::with_capacity(m);
            for i in 0..m {
                arr.push((((i as i64) + 1) * 6 + 1) % 1_000_003);
            }
            let mut acc = 0_i64;
            for i in 0..m {
                acc = (acc + (arr[i] + arr[m - 1 - i]) % 1_000_003) % 1_000_003;
            }
            acc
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
