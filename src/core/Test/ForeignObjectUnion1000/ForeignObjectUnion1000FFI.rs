// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn union_objects(
    left: &std::collections::HashMap<String, i64>,
    right: &std::collections::HashMap<String, i64>,
) -> std::collections::HashMap<String, i64> {
    let mut out = std::collections::HashMap::with_capacity(left.len() + right.len());
    for (k, &v) in right {
        out.insert(k.clone(), v);
    }
    for (k, &v) in left {
        out.insert(k.clone(), v);
    }
    out
}

fn fold_object<F>(f: F, init: i64, m: &std::collections::HashMap<String, i64>) -> i64
where
    F: Fn(i64, &str, i64) -> i64,
{
    let mut acc = init;
    for (k, &v) in m {
        acc = f(acc, k.as_str(), v);
    }
    acc
}

pub fn Test_ForeignObjectUnion1000FFI_makeAction(n: i64) -> crate::UnknownType {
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
            let merged = union_objects(&left, &right);
            fold_object(|acc, _k, v| acc + v, merged.len() as i64, &merged)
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
