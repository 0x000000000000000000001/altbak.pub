// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

struct ReaderEnv<'a> {
    mul: i64,
    bias: i64,
    mask: i64,
    eff_ref: &'a std::cell::Cell<i64>,
}

fn rse_step(env: &ReaderEnv<'_>, s: i64, i: i64) -> i64 {
    let cur = ((s as i32).wrapping_mul(env.mul as i32) as i64 + env.bias + i) & env.mask;
    if i % 4 == 0 {
        env.eff_ref.set((env.eff_ref.get() + cur) & env.mask);
    }
    cur
}

pub fn Test_TransformersReaderStateEffect1000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let eff_ref = std::cell::Cell::new(7_i64);
            let env = ReaderEnv {
                mul: 1103515245,
                bias: 12345,
                mask: 1048575,
                eff_ref: &eff_ref,
            };
            let st = (0..count.max(0)).fold(1_i64, |s, i| rse_step(&env, s, i));
            (st + eff_ref.get()) & env.mask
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
