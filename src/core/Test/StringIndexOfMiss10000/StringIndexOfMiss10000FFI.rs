// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

enum MaybeIndex {
    Nothing,
    Just(i64),
}

fn index_of(pattern: &str, input: &str) -> MaybeIndex {
    match input.find(pattern) {
        None => MaybeIndex::Nothing,
        // These fixtures contain ASCII only, so byte and UTF-16 indices coincide.
        Some(idx) => MaybeIndex::Just(idx as i64),
    }
}

fn from_maybe(fallback: i64, result: MaybeIndex) -> i64 {
    match result {
        MaybeIndex::Just(v) => v,
        MaybeIndex::Nothing => fallback,
    }
}

pub fn Test_StringIndexOfMiss10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let mut s = "a".repeat(n.max(0) as usize);
        s.push_str("needle");
        let fixture = std::rc::Rc::new(s);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let byte_len = ((count.max(0) as usize) + "needle".len()).min(fixture.len());
            from_maybe(-1, index_of("absent", &fixture[..byte_len]))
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
