// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn math_step(i: i64, acc: f64) -> f64 {
    let x = (i as f64) * 0.001 + 1.0;
    acc + (x.sin().abs() + x.cos().abs() + 1.0).sqrt()
}

pub fn Test_NumberMathChain10000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let acc = (0..count.max(0)).fold(0.0_f64, |acc, i| math_step(i, acc));
            (acc * 100.0).floor() as i64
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
