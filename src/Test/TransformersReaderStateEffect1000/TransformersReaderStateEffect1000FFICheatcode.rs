// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_TransformersReaderStateEffect1000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            const MUL: i32 = 1103515245;
            const BIAS: i64 = 12345;
            const MASK: i64 = 1048575;
            let mut st = 1_i64;
            let mut ref_val = 7_i64;
            for i in 0..count.max(0) {
                st = ((st as i32).wrapping_mul(MUL) as i64 + BIAS + i) & MASK;
                if (i & 3) == 0 {
                    ref_val = (ref_val + st) & MASK;
                }
            }
            (st + ref_val) & MASK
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
