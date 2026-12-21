// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn unfoldr<A, B, F>(f: F, mut seed: B) -> Vec<A>
where
    F: Fn(B) -> Option<(A, B)>,
{
    let mut out = Vec::new();
    while let Some((v, next)) = f(seed) {
        out.push(v);
        seed = next;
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

pub fn Test_UnfoldableUnfoldrRange10000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let arr = unfoldr(
                |i| {
                    if i > count {
                        None
                    } else {
                        Some((i, i + 1))
                    }
                },
                1_i64,
            );
            let (_idx, total) = foldl(
                |(idx, total), &v| (idx + 1, total + (1 + (idx % 2)) * v),
                (0_i64, 0_i64),
                &arr,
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
