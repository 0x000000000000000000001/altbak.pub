// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn bench_foldl<A, B, F>(f: F, initial: B, values: &[A]) -> B
where
    F: Fn(B, &A) -> B,
{
    let mut acc = initial;
    for value in values {
        acc = f(acc, value);
    }
    acc
}

fn parse_int32(s: &str) -> Option<i64> {
    s.parse::<i32>().ok().map(|v| v as i64)
}

pub fn Test_IntFromStringLoop1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let samples: std::rc::Rc<Vec<String>> = std::rc::Rc::new(
            (0..len as i64)
                .map(|i| match i % 4 {
                    0 => (i * 13 + 7).to_string(),
                    1 => (-(i * 7 + 3)).to_string(),
                    2 => format!("notanint{}", i),
                    _ => (i * 5 + 11).to_string(),
                })
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &samples[..(count.max(0) as usize).min(samples.len())];
            bench_foldl(
                |acc, s| match parse_int32(s) {
                    Some(v) => acc + v,
                    None => acc - 1,
                },
                0_i64,
                slice,
            )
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
