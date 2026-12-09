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

fn traverse_with_index<A, B, F>(f: F, xs: &[A]) -> Option<Vec<B>>
where
    F: Fn(usize, &A) -> Option<B>,
{
    let mut out = Vec::with_capacity(xs.len());
    for (i, x) in xs.iter().enumerate() {
        out.push(f(i, x)?);
    }
    Some(out)
}

fn weighted_checksum(values: &[i64]) -> i64 {
    let (_idx, total) = bench_foldl(
        |(idx, total), &value| (idx + 1, total + (1 + (idx & 1)) * value),
        (0_i64, 0_i64),
        values,
    );
    total
}

pub fn Test_FoldableTraverseWithIndex10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=n.max(0)).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &input[..(count.max(0) as usize).min(input.len())];
            match traverse_with_index(
                |i, &x| {
                    if x > 0 {
                        Some(x + (i as i64) % 7)
                    } else {
                        None
                    }
                },
                slice,
            ) {
                Some(res) => weighted_checksum(&res),
                None => -1,
            }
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
