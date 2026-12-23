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

fn sort_array<F>(cmp: F, values: &[i64]) -> Vec<i64>
where
    F: Fn(i64, i64) -> std::cmp::Ordering,
{
    let mut result = values.to_vec();
    result.sort_by(|&a, &b| cmp(a, b));
    result
}

pub fn Test_ArraySortDescending10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0);
        let values: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((0..len).map(|i| len - i).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let slice = &values[..(count.max(0) as usize).min(values.len())];
            let result = sort_array(|left, right| left.cmp(&right), slice);
            weighted_checksum(&result)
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
