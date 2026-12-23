// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_StringCharEnumFold2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let big = std::rc::Rc::new("Hello_World_0123_éàü_PureScript_".repeat(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut hash = 0_i64;
            let mut cu_len = 0_i64;
            for c in big.chars() {
                let mut u = c as u32;
                if (97..=122).contains(&u) {
                    u -= 32;
                } else if (65..=90).contains(&u) {
                    u += 32;
                } else if (224..=246).contains(&u) {
                    u -= 32;
                }
                hash = (hash * 31 + (u as i64)) % 1_000_003;
                cu_len += 1;
            }
            (hash + cu_len) % 1_000_003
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
