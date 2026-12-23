// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn code_unit_length(value: &str) -> i64 {
    value
        .chars()
        .fold(0_i64, |acc, cp| acc + cp.len_utf16() as i64)
}

pub fn Test_StringCodeUnitsLengthUnicode1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let unit = "a😀é";
        let unit_bytes = unit.len();
        let fixture = std::rc::Rc::new(unit.repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let byte_len = ((count.max(0) as usize) * unit_bytes).min(fixture.len());
            code_unit_length(&fixture[..byte_len])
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
