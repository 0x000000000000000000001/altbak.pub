// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn concat_arrays<A: Clone>(chunks: &[Vec<A>]) -> Vec<A> {
    let total: usize = chunks.iter().map(|ch| ch.len()).sum();
    let mut out = Vec::with_capacity(total);
    for ch in chunks {
        out.extend_from_slice(ch);
    }
    out
}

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

pub fn Test_ArrayConcat100x100FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let chunks: std::rc::Rc<Vec<Vec<i64>>> = std::rc::Rc::new(
            (0..len)
                .map(|i| (0..100).map(|j| (i * 100 + j + 1) as i64).collect())
                .collect(),
        );
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &chunks[..(count.max(0) as usize).min(chunks.len())];
            let flat = concat_arrays(slice);
            let (_idx, total) = foldl(
                |(idx, total), &v| (idx + 1, total + (1 + (idx % 2)) * v),
                (0_i64, 0_i64),
                &flat,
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
