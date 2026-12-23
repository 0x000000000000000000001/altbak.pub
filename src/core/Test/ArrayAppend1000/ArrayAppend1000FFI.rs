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

fn append_array<A: Clone>(left: &[A], right: &[A]) -> Vec<A> {
    let mut result = Vec::with_capacity(left.len() + right.len());
    result.extend_from_slice(left);
    result.extend_from_slice(right);
    result
}

pub fn Test_ArrayAppend1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0);
        let left: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=len).collect());
        let right: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=len).map(|i| len + i).collect());
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(left.len());
            let result = append_array(&left[..k], &right[..k]);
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
