// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn map_maybe<A, B, F>(f: F, values: &[A]) -> Vec<B>
where
    F: Fn(&A) -> Option<B>,
{
    values.iter().filter_map(f).collect()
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

pub fn Test_ArrayMapMaybe10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=n).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &input[..(count.max(0) as usize).min(input.len())];
            let mapped = map_maybe(
                |&x| {
                    if x % 3 == 0 {
                        None
                    } else {
                        Some(x * 2 + 1)
                    }
                },
                slice,
            );
            let (_idx, total) = foldl(
                |(idx, total), &v| (idx + 1, total + (1 + (idx % 2)) * v),
                (0_i64, 0_i64),
                &mapped,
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
