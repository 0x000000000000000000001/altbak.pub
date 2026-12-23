// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn ack_cps(m: i64, n: i64, k: &dyn Fn(i64) -> i64) -> i64 {
    if m == 0 {
        k(n + 1)
    } else if n == 0 {
        ack_cps(m - 1, 1, k)
    } else {
        ack_cps(m, n - 1, &|v| ack_cps(m - 1, v, k))
    }
}

pub fn Test_PureAckermannCps33FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            ack_cps(count, 3, &|x| x)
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
