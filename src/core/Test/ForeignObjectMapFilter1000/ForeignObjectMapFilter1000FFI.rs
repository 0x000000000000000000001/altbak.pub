// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

fn map_object<F>(
    f: F,
    m: &std::collections::HashMap<String, i64>,
) -> std::collections::HashMap<String, i64>
where
    F: Fn(i64) -> i64,
{
    let mut out = std::collections::HashMap::with_capacity(m.len());
    for (k, &v) in m {
        out.insert(k.clone(), f(v));
    }
    out
}

fn filter_object<P>(
    p: P,
    m: &std::collections::HashMap<String, i64>,
) -> std::collections::HashMap<String, i64>
where
    P: Fn(i64) -> bool,
{
    let mut out = std::collections::HashMap::new();
    for (k, &v) in m {
        if p(v) {
            out.insert(k.clone(), v);
        }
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

pub fn Test_ForeignObjectMapFilter1000FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let len = n.max(0) as usize;
        let mut obj = std::collections::HashMap::with_capacity(len);
        for i in 0..len {
            obj.insert(format!("k{}", i), (i + 1) as i64);
        }
        let obj = std::rc::Rc::new(obj);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |_count: i64| -> i64 {
            let mapped = map_object(|v| v * 3 + 1, &obj);
            let filtered = filter_object(|v| v % 2 == 0, &mapped);
            fold_object(|acc, _k, v| acc + v, filtered.len() as i64, &filtered)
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
