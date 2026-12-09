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

fn sort_strings(xs: &[String]) -> Vec<String> {
    let mut out = xs.to_vec();
    out.sort();
    out
}

pub fn Test_StringSort100FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let words: std::rc::Rc<Vec<String>> = std::rc::Rc::new(
            (0..n.max(0))
                .map(|i| format!("word_{}_{}", (i * 73 + 19) % 97, i))
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &words[..(count.max(0) as usize).min(words.len())];
            let sorted = sort_strings(slice);
            let (_idx, total) = bench_foldl(
                |(idx, acc), s| {
                    let contrib = (1 + idx % 3) * (s.len() as i64 * 17 + s.as_bytes()[5] as i64);
                    (idx + 1, acc + contrib)
                },
                (0_i64, 0_i64),
                &sorted,
            );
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
