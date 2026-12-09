// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ArrayAppend1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut left = Vec::with_capacity(len);
        let mut right = Vec::with_capacity(len);
        for i in 0..len {
            left.push((i + 1) as i64);
            right.push((len + i + 1) as i64);
        }
        let left = std::rc::Rc::new(left);
        let right = std::rc::Rc::new(right);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(left.len());
            let mut result = Vec::with_capacity(k * 2);
            result.extend_from_slice(&left[..k]);
            result.extend_from_slice(&right[..k]);
            let mut total = 0_i64;
            for (i, &v) in result.iter().enumerate() {
                total += (1 + ((i as i64) & 1)) * v;
            }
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
