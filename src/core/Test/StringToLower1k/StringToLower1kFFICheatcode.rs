// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_StringToLower1kFFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input = std::rc::Rc::new("HelloWorld_PureScript2026 ".repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let out = input.to_lowercase();
            let mut total = 0_i64;
            for &b in out.as_bytes() {
                total += b as i64;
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
