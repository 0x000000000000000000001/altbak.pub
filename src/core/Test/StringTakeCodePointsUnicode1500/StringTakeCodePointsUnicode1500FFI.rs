// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn foldl<A, B, F>(f: F, initial: B, values: &[A]) -> B
where
    F: Fn(B, &A) -> B,
{
    let mut acc = initial;
    for value in values {
        acc = f(acc, value);
    }
    acc
}

fn string_checksum(value: &str) -> i64 {
    let cps: Vec<char> = value.chars().collect();
    foldl(|total, &cp| total + cp as i64, 0_i64, &cps)
}

fn take_code_points(count: usize, value: &str) -> String {
    value.chars().take(count).collect()
}

pub fn Test_StringTakeCodePointsUnicode1500FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let unit = "a😀é";
        let unit_bytes = unit.len();
        let fixture = std::rc::Rc::new(unit.repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = count.max(0) as usize;
            let byte_len = (k * unit_bytes).min(fixture.len());
            let result = take_code_points(k + k / 2, &fixture[..byte_len]);
            string_checksum(&result)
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
