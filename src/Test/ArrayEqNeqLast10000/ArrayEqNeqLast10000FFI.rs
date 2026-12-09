// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn eq_array<A, F>(equal: F, left: &[A], right: &[A]) -> bool
where
    F: Fn(&A, &A) -> bool,
{
    if left.len() != right.len() {
        return false;
    }
    left.iter().zip(right.iter()).all(|(l, r)| equal(l, r))
}

pub fn Test_ArrayEqNeqLast10000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let left: std::rc::Rc<Vec<i64>> = std::rc::Rc::new((1..=(len as i64)).collect());
        let mut right_vec: Vec<i64> = (1..=(len as i64)).collect();
        if len > 0 {
            right_vec[len - 1] = (len as i64) + 1;
        }
        let right = std::rc::Rc::new(right_vec);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(left.len());
            if eq_array(|l, r| l == r, &left[..k], &right[..k]) {
                1
            } else {
                0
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
