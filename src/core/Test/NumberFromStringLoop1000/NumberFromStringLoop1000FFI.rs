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

fn parse_number(s: &str) -> Option<f64> {
    s.parse::<f64>().ok().filter(|v| v.is_finite())
}

pub fn Test_NumberFromStringLoop1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let samples: std::rc::Rc<Vec<String>> = std::rc::Rc::new(
            (0..len as i64)
                .map(|i| match i % 4 {
                    0 => format!("{}.25", i % 97),
                    1 => format!("-{}.5", (i % 53) + 1),
                    2 => format!("{}.5e2", (i % 9) + 1),
                    _ => format!("badnum{}", i),
                })
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &samples[..(count.max(0) as usize).min(samples.len())];
            let total = bench_foldl(
                |acc, s| match parse_number(s) {
                    Some(v) => acc + v,
                    None => acc - 1.0,
                },
                0.0_f64,
                slice,
            );
            (total * 100.0).floor() as i64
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
