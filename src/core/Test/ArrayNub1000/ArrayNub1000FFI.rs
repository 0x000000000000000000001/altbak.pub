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

fn nub_ord(xs: &[i64]) -> Vec<i64> {
    let mut indexed: Vec<(usize, i64)> = xs.iter().copied().enumerate().collect();
    indexed.sort_by(|a, b| a.1.cmp(&b.1).then_with(|| a.0.cmp(&b.0)));
    let mut dedup: Vec<(usize, i64)> = Vec::with_capacity(indexed.len());
    for (i, &p) in indexed.iter().enumerate() {
        if i == 0 || p.1 != indexed[i - 1].1 {
            dedup.push(p);
        }
    }
    dedup.sort_by_key(|p| p.0);
    dedup.into_iter().map(|p| p.1).collect()
}

fn weighted_checksum(values: &[i64]) -> i64 {
    let (_idx, total) = bench_foldl(
        |(idx, total), &value| (idx + 1, total + (1 + (idx & 1)) * value),
        (0_i64, 0_i64),
        values,
    );
    total
}

pub fn Test_ArrayNub1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input: std::rc::Rc<Vec<i64>> = std::rc::Rc::new(
            (0..n.max(0))
                .map(|i| (i * 37 + 13) % 251)
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &input[..(count.max(0) as usize).min(input.len())];
            let res = nub_ord(slice);
            weighted_checksum(&res)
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
