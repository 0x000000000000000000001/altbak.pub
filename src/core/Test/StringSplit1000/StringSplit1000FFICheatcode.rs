// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn string_checksum(value: &str) -> i64 {
    let mut total = 0_i64;
    for cp in value.chars() {
        total += cp as i64;
    }
    total
}

pub fn Test_StringSplit1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let parts = vec!["abc"; n.max(0) as usize];
        let fixture = std::rc::Rc::new(parts.join(","));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = count.max(0) as usize;
            let byte_len = if k > 0 { k * 4 - 1 } else { 0 }.min(fixture.len());
            let parts: Vec<&str> = fixture[..byte_len].split(',').collect();
            let mut total = parts.len() as i64;
            for part in parts {
                total += string_checksum(part);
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
