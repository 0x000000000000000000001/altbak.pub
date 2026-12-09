// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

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

fn weighted_checksum(values: &[i64]) -> i64 {
    let (_idx, total) = foldl(
        |(idx, total), &value| (idx + 1, total + (1 + (idx & 1)) * value),
        (0_i64, 0_i64),
        values,
    );
    total
}

enum MaybeVal<A> {
    Nothing,
    Just(A),
}

fn map_maybe<A, B, F>(f: F, value: MaybeVal<A>) -> MaybeVal<B>
where
    F: FnOnce(A) -> B,
{
    match value {
        MaybeVal::Nothing => MaybeVal::Nothing,
        MaybeVal::Just(v) => MaybeVal::Just(f(v)),
    }
}

fn apply_maybe<A, B, F>(f: MaybeVal<F>, value: MaybeVal<A>) -> MaybeVal<B>
where
    F: FnOnce(A) -> B,
{
    match (f, value) {
        (MaybeVal::Just(func), MaybeVal::Just(v)) => MaybeVal::Just(func(v)),
        _ => MaybeVal::Nothing,
    }
}

// Match Data.Traversable.traverseArrayImpl: small leaves and balanced
// applicative concatenation. Both branches evaluate even after a Nothing.
fn traverse_range<F>(f: &F, values: &[i64], bottom: usize, top: usize) -> MaybeVal<Vec<i64>>
where
    F: Fn(i64) -> MaybeVal<i64>,
{
    match top - bottom {
        0 => MaybeVal::Just(Vec::new()),
        1 => map_maybe(|a| vec![a], f(values[bottom])),
        2 => apply_maybe(
            map_maybe(|a| move |b| vec![a, b], f(values[bottom])),
            f(values[bottom + 1]),
        ),
        3 => apply_maybe(
            apply_maybe(
                map_maybe(|a| move |b| move |c| vec![a, b, c], f(values[bottom])),
                f(values[bottom + 1]),
            ),
            f(values[bottom + 2]),
        ),
        _ => {
            let pivot = bottom + ((top - bottom) / 4) * 2;
            apply_maybe(
                map_maybe(
                    |left: Vec<i64>| {
                        move |right: Vec<i64>| {
                            let mut out = Vec::with_capacity(left.len() + right.len());
                            out.extend_from_slice(&left);
                            out.extend_from_slice(&right);
                            out
                        }
                    },
                    traverse_range(f, values, bottom, pivot),
                ),
                traverse_range(f, values, pivot, top),
            )
        }
    }
}

fn traverse_maybe<F>(f: F, values: &[i64]) -> MaybeVal<Vec<i64>>
where
    F: Fn(i64) -> MaybeVal<i64>,
{
    traverse_range(&f, values, 0, values.len())
}

pub fn Test_TraverseMaybeFailFirst1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let values: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=n).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &values[..(count.max(0) as usize).min(values.len())];
            let rejected = 1_i64;
            let result = traverse_maybe(
                |value| {
                    if value == rejected {
                        MaybeVal::Nothing
                    } else {
                        MaybeVal::Just(value + 1)
                    }
                },
                slice,
            );
            match result {
                MaybeVal::Nothing => -1,
                MaybeVal::Just(out) => weighted_checksum(&out),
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
