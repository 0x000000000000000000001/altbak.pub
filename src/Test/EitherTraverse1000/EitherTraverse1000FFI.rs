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

fn traverse_either<A, B, E, F>(f: F, xs: &[A]) -> Result<Vec<B>, E>
where
    F: Fn(&A) -> Result<B, E>,
{
    let mut out = Vec::with_capacity(xs.len());
    for x in xs {
        out.push(f(x)?);
    }
    Ok(out)
}

pub fn Test_EitherTraverse1000FFI_makeAction(size: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let xs: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=size.max(0)).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &xs[..(count.max(0) as usize).min(xs.len())];
            let r1 = match traverse_either(
                |&x| if x > 2000 { Err(()) } else { Ok(x * 3 + 1) },
                slice,
            ) {
                Ok(ys1) => bench_foldl(|acc, &v| (acc + v) % 1000003, 0_i64, &ys1),
                Err(()) => -1,
            };
            let r2 = match traverse_either(
                |&x| if x > 950 { Err(()) } else { Ok(x * 3 + 1) },
                slice,
            ) {
                Ok(ys2) => ys2.len() as i64,
                Err(()) => 77,
            };
            r1 + r2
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
