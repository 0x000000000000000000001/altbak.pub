// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

pub fn Test_ForeignObjectUnion1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let half = len / 2;
        let mut left = std::collections::HashMap::with_capacity(len);
        let mut right = std::collections::HashMap::with_capacity(len);
        for i in 0..len {
            left.insert(format!("k{}", i), (i + 1) as i64);
            right.insert(format!("k{}", i + half), (i + 10001) as i64);
        }
        let left = std::rc::Rc::new(left);
        let right = std::rc::Rc::new(right);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mut merged: std::collections::HashMap<&str, i64> =
                std::collections::HashMap::with_capacity(left.len() + right.len());
            for (k, &v) in right.iter() {
                merged.insert(k.as_str(), v);
            }
            for (k, &v) in left.iter() {
                merged.insert(k.as_str(), v);
            }
            let mut total = merged.len() as i64;
            for &v in merged.values() {
                total += v;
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
