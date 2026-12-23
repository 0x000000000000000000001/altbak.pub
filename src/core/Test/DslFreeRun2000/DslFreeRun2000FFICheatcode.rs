// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod ffi_impl_dsl_free_run_2000_cheat {
    const MOD: i64 = 1_000_003;

    pub fn run(count: i64) -> i64 {
        let n = count.max(0);
        let mut st = 17_i64;
        let mut em = 0_i64;
        for x in 0..n {
            st = (st + x * 3 + 7) % MOD;
            if (x & 3) == 0 {
                em = (em * 31 + st) % MOD;
            }
        }
        (st * 7 + em) % MOD
    }
}

pub fn Test_DslFreeRun2000FFICheatcode_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ffi_impl_dsl_free_run_2000_cheat::run(count)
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
