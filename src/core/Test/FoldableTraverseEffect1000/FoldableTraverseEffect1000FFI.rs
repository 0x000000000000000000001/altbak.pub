// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn traverse_effect<A, B, F, E>(f: F, values: &[A]) -> Vec<B>
where
    F: Fn(&A) -> E,
    E: FnOnce() -> B,
{
    let mut out = Vec::with_capacity(values.len());
    for value in values {
        out.push(f(value)());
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

pub fn Test_FoldableTraverseEffect1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let input: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=n).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &input[..(count.max(0) as usize).min(input.len())];
            let acc_ref = std::cell::Cell::new(0_i64);
            let prefix = traverse_effect(
                |&x| {
                    let acc_ref = &acc_ref;
                    move || {
                        let next = acc_ref.get() + x;
                        acc_ref.set(next);
                        next
                    }
                },
                slice,
            );
            let (_idx, total) = foldl(
                |(idx, total), &v| (idx + 1, total + (1 + (idx % 2)) * v),
                (0_i64, 0_i64),
                &prefix,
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
